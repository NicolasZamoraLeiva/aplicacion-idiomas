package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/conjugate"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/profile"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

func (a *App) handleConjugateGET(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.showConjugate(w, r, false, nil)
}

func (a *App) handleConjugatePOST(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fragment := r.URL.Query().Get("fragment") == "1"
	if err := r.ParseForm(); err != nil {
		a.fail(w, err)
		return
	}
	sessionID, err1 := strconv.ParseInt(r.FormValue("session_id"), 10, 64)
	itemID, err2 := strconv.ParseInt(r.FormValue("item_id"), 10, 64)
	if err1 != nil || err2 != nil {
		a.showConjugate(w, r, fragment, nil)
		return
	}
	sess, err := profile.LoadSession(r.Context(), a.profile, sessionID)
	if err != nil || sess.Activity != a.conjugator.Info().ID {
		a.showConjugate(w, r, fragment, nil)
		return
	}
	if sess.Finished {
		view := a.conjugateView(sess, conjugate.Prompt{}, nil)
		view.HasResult = false
		a.render(w, view, fragment)
		return
	}
	row, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok || row.ItemID != itemID {
		a.showConjugate(w, r, fragment, nil)
		return
	}
	prompt, err := decodeConjugate(row)
	if err != nil {
		a.fail(w, err)
		return
	}
	if row.Answered {
		if r.FormValue("continue") == "1" {
			a.continueAfterTable(w, r, fragment, sess, prompt)
			return
		}
		a.showConjugateAnswered(w, r, fragment, sess, prompt, row)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.conjugator.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sub := conjugate.Submission{Answer: r.FormValue("answer"), Cells: map[string]string{}}
	if prompt.Input == conjugate.InputTable {
		for _, slot := range conjugate.Slots {
			sub.Cells[slot] = r.FormValue("cell_" + slot)
		}
	}
	result := a.conjugator.Grade(prompt, sub, gradeLimits(settings))
	given := conjugate.DisplayGiven(prompt, sub)
	updated, recorded, err := profile.RecordAnswer(r.Context(), a.profile, sess, prompt.VerbID, profile.Attempt{
		PromptText: prompt.Summary,
		Given:      given,
		Distance:   result.Distance,
		Points:     result.Points,
		Outcome:    result.Outcome,
	}, sess.Mode == "quiz" && sess.Asked+1 >= sess.QuestionCount)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !recorded {
		a.showConjugateAnswered(w, r, fragment, updated, prompt, row)
		return
	}
	state := conjugateResult(prompt, given, result.Outcome, result.Points)
	if prompt.Input == conjugate.InputTable {
		if err := a.saveTableReview(r.Context(), updated.ID, sub.Cells); err != nil {
			a.fail(w, err)
			return
		}
		a.renderTableReview(w, fragment, updated, prompt, sub.Cells, settings)
		return
	}
	if updated.Finished {
		a.render(w, a.conjugateView(updated, prompt, state), fragment)
		return
	}
	next, err := a.ensureConjugatePrompt(r.Context(), updated, settings)
	if errors.Is(err, conjugate.ErrNone) {
		view := a.conjugateView(updated, conjugate.Prompt{}, state)
		view.HasPrompt = false
		a.render(w, view, fragment)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.renderConjugate(w, fragment, updated, next, state, settings)
}

func (a *App) showConjugateAnswered(w http.ResponseWriter, r *http.Request, fragment bool, sess profile.Session, prompt conjugate.Prompt, row profile.Prompt) {
	if prompt.Input == conjugate.InputTable {
		settings, err := a.activitySettings(r.Context(), a.conjugator.Info().ID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.renderTableReview(w, fragment, sess, prompt, tableCells(row), settings)
		return
	}
	attempt, ok, err := profile.LastAttempt(r.Context(), a.profile, sess.ID, prompt.VerbID)
	if err != nil {
		a.fail(w, err)
		return
	}
	var state *resultState
	if ok {
		state = conjugateResult(prompt, attempt.Given, attempt.Outcome, attempt.Points)
	}
	if sess.Finished {
		a.render(w, a.conjugateView(sess, prompt, state), fragment)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.conjugator.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	next, err := a.ensureConjugatePrompt(r.Context(), sess, settings)
	if errors.Is(err, conjugate.ErrNone) {
		a.render(w, a.noVerbsView(), fragment)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	fresh, err := profile.LoadSession(r.Context(), a.profile, sess.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.renderConjugate(w, fragment, fresh, next, state, settings)
}

func (a *App) showConjugate(w http.ResponseWriter, r *http.Request, fragment bool, state *resultState) {
	settings, err := a.activitySettings(r.Context(), a.conjugator.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sess, err := a.ensureActivitySession(r.Context(), a.conjugator.Info().ID, settings)
	if err != nil {
		a.fail(w, err)
		return
	}
	if row, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID); err != nil {
		a.fail(w, err)
		return
	} else if ok && row.Answered {
		prompt, err := decodeConjugate(row)
		if err != nil {
			a.fail(w, err)
			return
		}
		if prompt.Input == conjugate.InputTable {
			a.renderTableReview(w, fragment, sess, prompt, tableCells(row), settings)
			return
		}
	}
	prompt, err := a.ensureConjugatePrompt(r.Context(), sess, settings)
	if errors.Is(err, conjugate.ErrNone) {
		a.render(w, a.noVerbsView(), fragment)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	fresh, err := profile.LoadSession(r.Context(), a.profile, sess.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.renderConjugate(w, fragment, fresh, prompt, state, settings)
}

func (a *App) renderConjugate(w http.ResponseWriter, fragment bool, sess profile.Session, p conjugate.Prompt, state *resultState, settings map[string]string) {
	view := a.conjugateView(sess, p, state)
	if view.HasPrompt && p.Input != conjugate.InputTable && settings["tap_translation"] != "0" {
		view.Hints = p.Accepted
	}
	a.render(w, view, fragment)
}

func (a *App) ensureActivitySession(ctx context.Context, activityID string, settings map[string]string) (profile.Session, error) {
	mode := settings["mode"]
	if mode != "quiz" {
		mode = "instant"
	}
	if sess, ok, err := profile.FindOpen(ctx, a.profile, activityID, mode); err != nil || ok {
		return sess, err
	}
	questions := 0
	if mode == "quiz" {
		questions = atoi(settings["quiz_size"], 10)
		if questions < 1 {
			questions = 1
		}
	}
	return profile.CreateSession(ctx, a.profile, activityID, mode, questions)
}

func (a *App) activitySettings(ctx context.Context, activityID string) (map[string]string, error) {
	all, err := a.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	return all[activityID], nil
}

func (a *App) ensureConjugatePrompt(ctx context.Context, sess profile.Session, settings map[string]string) (conjugate.Prompt, error) {
	if row, ok, err := profile.CurrentPrompt(ctx, a.profile, sess.ID); err != nil {
		return conjugate.Prompt{}, err
	} else if ok && !row.Answered {
		return decodeConjugate(row)
	}
	exclude, err := profile.AttemptItemIDs(ctx, a.profile, sess.ID)
	if err != nil {
		return conjugate.Prompt{}, err
	}
	prompt, err := a.conjugator.Next(ctx, conjugate.Request{
		UserLang:    settings["user_lang"],
		TargetLang:  settings["target_lang"],
		Exercise:    settings["exercise"],
		Band:        atoi(settings["difficulty"], 0),
		Input:       settings["input"],
		OptionCount: atoi(settings["option_count"], 4),
		Distractors: settings["distractors"],
		Exclude:     exclude,
	})
	if err != nil {
		return conjugate.Prompt{}, err
	}
	if err := a.saveConjugatePrompt(ctx, sess.ID, prompt); err != nil {
		return conjugate.Prompt{}, err
	}
	return prompt, nil
}

func (a *App) saveConjugatePrompt(ctx context.Context, sessionID int64, prompt conjugate.Prompt) error {
	if prompt.Choices == nil {
		prompt.Choices = []conjugate.Choice{}
	}
	choices, err := json.Marshal(prompt.Choices)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(storedConjugate{Kind: prompt.Kind, Slot: prompt.Slot, Requested: prompt.Requested})
	if err != nil {
		return err
	}
	return profile.SavePrompt(ctx, a.profile, profile.Prompt{
		SessionID:    sessionID,
		ItemID:       prompt.VerbID,
		PromptLang:   prompt.PromptLang,
		AnswerLang:   prompt.AnswerLang,
		Text:         prompt.Summary,
		Input:        prompt.Input,
		ChoicesJSON:  string(choices),
		AcceptedJSON: string(raw),
	})
}

type storedConjugate struct {
	Kind      string `json:"kind"`
	Slot      string `json:"slot"`
	Requested string `json:"requested,omitempty"`
}

func decodeConjugate(row profile.Prompt) (conjugate.Prompt, error) {
	var choices []conjugate.Choice
	trimmed := strings.TrimSpace(row.ChoicesJSON)
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &choices); err != nil {
			return conjugate.Prompt{}, err
		}
	}
	var stored storedConjugate
	if err := json.Unmarshal([]byte(row.AcceptedJSON), &stored); err != nil {
		return conjugate.Prompt{}, err
	}
	return conjugate.Restore(conjugate.Prompt{
		VerbID:     row.ItemID,
		Kind:       stored.Kind,
		PromptLang: row.PromptLang,
		AnswerLang: row.AnswerLang,
		Slot:       stored.Slot,
		Requested:  stored.Requested,
		Input:      row.Input,
		Choices:    choices,
	})
}

func (a *App) conjugateView(sess profile.Session, p conjugate.Prompt, result *resultState) View {
	view := a.newPlay(a.conjugator.Info().ID, ui.T("activity.conjugate"), "/activities/conjugate/answer", sess, result)
	if result != nil && p.Kind == conjugate.KindIdentify {
		view.ResultBCP47 = "es"
	}
	if view.Finished || p.VerbID == 0 {
		return view
	}
	view.HasPrompt = true
	view.Word = p.Text
	view.Instruction = p.Instruction
	view.ChoiceLegend = p.ChoiceLegend
	view.TypeLabel = p.TypeLabel
	view.Input = p.Input
	view.ItemID = p.VerbID
	view.PromptBCP47 = bcp(p.PromptLang)
	view.AnswerBCP47 = bcp(p.AnswerLang)
	view.AnswerLanguage = ui.T("lang." + p.AnswerLang)
	view.PromptProgress = promptProgress(sess)
	if p.Kind == conjugate.KindIdentify {
		view.AnswerBCP47 = "es"
	}
	for _, choice := range p.Choices {
		view.Choices = append(view.Choices, choiceView{Value: choice.Value, Label: choice.Label})
	}
	if p.Input == conjugate.InputTable {
		focus := true
		for _, cell := range p.Cells {
			item := cellView{Slot: cell.Slot, Label: conjugate.SlotLabel(cell.Slot), Text: cell.Text, Filled: cell.Filled}
			if !cell.Filled && focus {
				item.Focus = true
				focus = false
			}
			view.Table = append(view.Table, item)
		}
	}
	return view
}

func conjugateResult(p conjugate.Prompt, given, outcome string, points float64) *resultState {
	lang := p.AnswerLang
	if p.Kind == conjugate.KindIdentify {
		lang = "es"
	}
	return &resultState{Outcome: outcome, Given: given, Accepted: p.Accepted, AnswerLang: lang, Points: points}
}

func (a *App) continueAfterTable(w http.ResponseWriter, r *http.Request, fragment bool, sess profile.Session, prompt conjugate.Prompt) {
	if prompt.Input != conjugate.InputTable {
		a.showConjugate(w, r, fragment, nil)
		return
	}
	if sess.Finished {
		a.render(w, a.conjugateView(sess, conjugate.Prompt{}, nil), fragment)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.conjugator.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	next, err := a.ensureConjugatePrompt(r.Context(), sess, settings)
	if errors.Is(err, conjugate.ErrNone) {
		a.render(w, a.noVerbsView(), fragment)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	fresh, err := profile.LoadSession(r.Context(), a.profile, sess.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.renderConjugate(w, fragment, fresh, next, nil, settings)
}

func (a *App) saveTableReview(ctx context.Context, sessionID int64, cells map[string]string) error {
	raw, err := json.Marshal(struct {
		Cells map[string]string `json:"cells"`
	}{Cells: cells})
	if err != nil {
		return err
	}
	return profile.UpdateChoices(ctx, a.profile, sessionID, string(raw))
}

func tableCells(row profile.Prompt) map[string]string {
	var stored struct {
		Cells map[string]string `json:"cells"`
	}
	if err := json.Unmarshal([]byte(row.ChoicesJSON), &stored); err != nil || stored.Cells == nil {
		return map[string]string{}
	}
	return stored.Cells
}

func (a *App) renderTableReview(w http.ResponseWriter, fragment bool, sess profile.Session, prompt conjugate.Prompt, cells map[string]string, settings map[string]string) {
	a.render(w, a.tableReviewView(sess, prompt, cells, gradeLimits(settings)), fragment)
}

func (a *App) tableReviewView(sess profile.Session, p conjugate.Prompt, cells map[string]string, limits grade.Limits) View {
	result := a.conjugator.Grade(p, conjugate.Submission{Cells: cells}, limits)
	view := a.newPlay(a.conjugator.Info().ID, ui.T("activity.conjugate"), "/activities/conjugate/answer", sess, conjugateResult(p, "", result.Outcome, result.Points))
	view.Finished = false
	view.HasPrompt = false
	view.Review = true
	view.Instruction = ui.T("prompt.table.review")
	view.ItemID = p.VerbID
	view.AnswerBCP47 = bcp(p.AnswerLang)
	view.AnswerLanguage = ui.T("lang." + p.AnswerLang)
	if sess.Mode == "quiz" {
		view.ShowScore = true
		view.PromptProgress = fmt.Sprintf(ui.T("prompt.question"), sess.Asked, sess.QuestionCount)
		view.Progress = fmt.Sprintf(ui.T("result.running"), sess.Asked, sess.QuestionCount, formatScore(sess.Score))
	}
	if sess.Finished {
		view.ContinueLabel = ui.T("prompt.see_score")
	} else {
		view.ContinueLabel = ui.T("prompt.next")
	}
	for _, mark := range conjugate.Marks(p, cells, limits) {
		note := ui.T("prompt.table.given_note")
		if mark.Outcome != "given" {
			note = outcomeLabel(mark.Outcome)
		}
		given := mark.Given
		if given == "" {
			given = "—"
		}
		view.Table = append(view.Table, cellView{
			Slot:         mark.Slot,
			Label:        conjugate.SlotLabel(mark.Slot),
			Text:         mark.Expected,
			Given:        given,
			Expected:     mark.Expected,
			Filled:       mark.Filled,
			Outcome:      mark.Outcome,
			OutcomeLabel: note,
		})
	}
	return view
}

func (a *App) noVerbsView() View {
	view := a.base()
	view.Kind = "message"
	view.Title = ui.T("activity.conjugate")
	view.CurrentActivity = a.conjugator.Info().ID
	view.MessageTitle = ui.T("message.no_verbs_title")
	view.Message = ui.T("error.no_verbs")
	view.MessageLink = "/settings"
	view.MessageLinkLabel = ui.T("message.settings_link")
	return view
}
