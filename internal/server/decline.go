package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/decline"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/profile"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

func (a *App) handleDeclineGET(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.showDecline(w, r, false, nil)
}

func (a *App) handleDeclinePOST(w http.ResponseWriter, r *http.Request) {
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
		a.showDecline(w, r, fragment, nil)
		return
	}
	sess, err := profile.LoadSession(r.Context(), a.profile, sessionID)
	if err != nil || sess.Activity != a.decliner.Info().ID {
		a.showDecline(w, r, fragment, nil)
		return
	}
	if sess.Finished {
		view := a.declineView(sess, decline.Prompt{}, nil)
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
		a.showDecline(w, r, fragment, nil)
		return
	}
	prompt, err := decodeDecline(row)
	if err != nil {
		a.fail(w, err)
		return
	}
	if row.Answered {
		if r.FormValue("continue") == "1" {
			a.continueAfterDeclineTable(w, r, fragment, sess, prompt)
			return
		}
		a.showDeclineAnswered(w, r, fragment, sess, prompt, row)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.decliner.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sub := decline.Submission{Answer: r.FormValue("answer"), Cells: map[string]string{}}
	if prompt.Input == decline.InputTable {
		for _, slot := range decline.Cases {
			sub.Cells[slot] = r.FormValue("cell_" + slot)
		}
	}
	result := a.decliner.Grade(prompt, sub, gradeLimits(settings))
	given := decline.DisplayGiven(prompt, sub)
	updated, recorded, err := profile.RecordAnswer(r.Context(), a.profile, sess, prompt.NounID, profile.Attempt{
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
		a.showDeclineAnswered(w, r, fragment, updated, prompt, row)
		return
	}
	state := declineResult(prompt, given, result.Outcome, result.Points)
	if prompt.Input == decline.InputTable {
		if err := a.saveDeclineTable(r.Context(), updated.ID, sub.Cells); err != nil {
			a.fail(w, err)
			return
		}
		a.render(w, a.declineTableReview(updated, prompt, sub.Cells, gradeLimits(settings)), fragment)
		return
	}
	if updated.Finished {
		a.render(w, a.declineView(updated, prompt, state), fragment)
		return
	}
	next, err := a.ensureDeclinePrompt(r.Context(), updated, settings)
	if errors.Is(err, decline.ErrNone) {
		view := a.declineView(updated, decline.Prompt{}, state)
		view.HasPrompt = false
		a.render(w, view, fragment)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.renderDecline(w, fragment, updated, next, state, settings)
}

func (a *App) showDeclineAnswered(w http.ResponseWriter, r *http.Request, fragment bool, sess profile.Session, prompt decline.Prompt, row profile.Prompt) {
	if prompt.Input == decline.InputTable {
		settings, err := a.activitySettings(r.Context(), a.decliner.Info().ID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.render(w, a.declineTableReview(sess, prompt, declineCells(row), gradeLimits(settings)), fragment)
		return
	}
	attempt, ok, err := profile.LastAttempt(r.Context(), a.profile, sess.ID, prompt.NounID)
	if err != nil {
		a.fail(w, err)
		return
	}
	var state *resultState
	if ok {
		state = declineResult(prompt, attempt.Given, attempt.Outcome, attempt.Points)
	}
	if sess.Finished {
		a.render(w, a.declineView(sess, prompt, state), fragment)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.decliner.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	next, err := a.ensureDeclinePrompt(r.Context(), sess, settings)
	if errors.Is(err, decline.ErrNone) {
		a.render(w, a.noNounsView(), fragment)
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
	a.renderDecline(w, fragment, fresh, next, state, settings)
}

func (a *App) showDecline(w http.ResponseWriter, r *http.Request, fragment bool, state *resultState) {
	settings, err := a.activitySettings(r.Context(), a.decliner.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sess, err := a.ensureActivitySession(r.Context(), a.decliner.Info().ID, settings)
	if err != nil {
		a.fail(w, err)
		return
	}
	if row, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID); err != nil {
		a.fail(w, err)
		return
	} else if ok && row.Answered {
		prompt, err := decodeDecline(row)
		if err != nil {
			a.fail(w, err)
			return
		}
		if prompt.Input == decline.InputTable {
			a.render(w, a.declineTableReview(sess, prompt, declineCells(row), gradeLimits(settings)), fragment)
			return
		}
	}
	prompt, err := a.ensureDeclinePrompt(r.Context(), sess, settings)
	if errors.Is(err, decline.ErrNone) {
		a.render(w, a.noNounsView(), fragment)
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
	a.renderDecline(w, fragment, fresh, prompt, state, settings)
}

func (a *App) renderDecline(w http.ResponseWriter, fragment bool, sess profile.Session, p decline.Prompt, state *resultState, settings map[string]string) {
	view := a.declineView(sess, p, state)
	if view.HasPrompt && p.Input != decline.InputTable && settings["tap_translation"] != "0" {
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

func (a *App) ensureDeclinePrompt(ctx context.Context, sess profile.Session, settings map[string]string) (decline.Prompt, error) {
	if row, ok, err := profile.CurrentPrompt(ctx, a.profile, sess.ID); err != nil {
		return decline.Prompt{}, err
	} else if ok && !row.Answered {
		return decodeDecline(row)
	}
	exclude, err := profile.AttemptItemIDs(ctx, a.profile, sess.ID)
	if err != nil {
		return decline.Prompt{}, err
	}
	prompt, err := a.decliner.Next(ctx, decline.Request{
		UserLang:    settings["user_lang"],
		TargetLang:  settings["target_lang"],
		Exercise:    settings["exercise"],
		PromptLang:  settings["prompt_lang"],
		Band:        atoi(settings["difficulty"], 0),
		Input:       settings["input"],
		OptionCount: atoi(settings["option_count"], 4),
		Distractors: settings["distractors"],
		Exclude:     exclude,
	})
	if err != nil {
		return decline.Prompt{}, err
	}
	if err := a.saveDeclinePrompt(ctx, sess.ID, prompt); err != nil {
		return decline.Prompt{}, err
	}
	return prompt, nil
}

func (a *App) saveDeclinePrompt(ctx context.Context, sessionID int64, prompt decline.Prompt) error {
	if prompt.Choices == nil {
		prompt.Choices = []decline.Choice{}
	}
	choices, err := json.Marshal(prompt.Choices)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(storedDecline{Kind: prompt.Kind, Slot: prompt.Slot})
	if err != nil {
		return err
	}
	return profile.SavePrompt(ctx, a.profile, profile.Prompt{
		SessionID:    sessionID,
		ItemID:       prompt.NounID,
		PromptLang:   prompt.PromptLang,
		AnswerLang:   prompt.AnswerLang,
		Text:         prompt.Summary,
		Input:        prompt.Input,
		ChoicesJSON:  string(choices),
		AcceptedJSON: string(raw),
	})
}

type storedDecline struct {
	Kind string `json:"kind"`
	Slot string `json:"slot"`
}

func decodeDecline(row profile.Prompt) (decline.Prompt, error) {
	var choices []decline.Choice
	trimmed := strings.TrimSpace(row.ChoicesJSON)
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &choices); err != nil {
			return decline.Prompt{}, err
		}
	}
	var stored storedDecline
	if err := json.Unmarshal([]byte(row.AcceptedJSON), &stored); err != nil {
		return decline.Prompt{}, err
	}
	return decline.Restore(decline.Prompt{
		NounID:     row.ItemID,
		Kind:       stored.Kind,
		PromptLang: row.PromptLang,
		AnswerLang: row.AnswerLang,
		Slot:       stored.Slot,
		Input:      row.Input,
		Choices:    choices,
	})
}

func (a *App) declineView(sess profile.Session, p decline.Prompt, result *resultState) View {
	view := a.newPlay(a.decliner.Info().ID, ui.T("activity.decline"), "/activities/decline/answer", sess, result)
	if result != nil && p.Kind == decline.KindIdentify {
		view.ResultBCP47 = "es"
	}
	if view.Finished || p.NounID == 0 {
		return view
	}
	view.HasPrompt = true
	view.Word = p.Text
	view.Instruction = p.Instruction
	view.ChoiceLegend = p.ChoiceLegend
	view.TypeLabel = p.TypeLabel
	view.Input = p.Input
	view.ItemID = p.NounID
	view.PromptBCP47 = bcp(p.PromptLang)
	view.AnswerBCP47 = bcp(p.AnswerLang)
	view.AnswerLanguage = ui.T("lang." + p.AnswerLang)
	view.PromptProgress = promptProgress(sess)
	if p.Kind == decline.KindIdentify {
		view.AnswerBCP47 = "es"
	}
	for _, choice := range p.Choices {
		view.Choices = append(view.Choices, choiceView{Value: choice.Value, Label: choice.Label})
	}
	if p.Input == decline.InputTable {
		focus := true
		for _, cell := range p.Cells {
			item := cellView{Slot: cell.Slot, Label: decline.CaseLabel(cell.Slot), Text: cell.Text, Filled: cell.Filled}
			if !cell.Filled && focus {
				item.Focus = true
				focus = false
			}
			view.Table = append(view.Table, item)
		}
	}
	return view
}

func declineResult(p decline.Prompt, given, outcome string, points float64) *resultState {
	lang := p.AnswerLang
	if p.Kind == decline.KindIdentify {
		lang = "es"
	}
	return &resultState{Outcome: outcome, Given: given, Accepted: p.Accepted, AnswerLang: lang, Points: points}
}

func (a *App) continueAfterDeclineTable(w http.ResponseWriter, r *http.Request, fragment bool, sess profile.Session, prompt decline.Prompt) {
	if prompt.Input != decline.InputTable {
		a.showDecline(w, r, fragment, nil)
		return
	}
	if sess.Finished {
		a.render(w, a.declineView(sess, decline.Prompt{}, nil), fragment)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.decliner.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	next, err := a.ensureDeclinePrompt(r.Context(), sess, settings)
	if errors.Is(err, decline.ErrNone) {
		a.render(w, a.noNounsView(), fragment)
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
	a.renderDecline(w, fragment, fresh, next, nil, settings)
}

func (a *App) saveDeclineTable(ctx context.Context, sessionID int64, cells map[string]string) error {
	raw, err := json.Marshal(struct {
		Cells map[string]string `json:"cells"`
	}{Cells: cells})
	if err != nil {
		return err
	}
	return profile.UpdateChoices(ctx, a.profile, sessionID, string(raw))
}

func declineCells(row profile.Prompt) map[string]string {
	var stored struct {
		Cells map[string]string `json:"cells"`
	}
	if err := json.Unmarshal([]byte(row.ChoicesJSON), &stored); err != nil || stored.Cells == nil {
		return map[string]string{}
	}
	return stored.Cells
}

func (a *App) declineTableReview(sess profile.Session, p decline.Prompt, cells map[string]string, limits grade.Limits) View {
	result := a.decliner.Grade(p, decline.Submission{Cells: cells}, limits)
	view := a.newPlay(a.decliner.Info().ID, ui.T("activity.decline"), "/activities/decline/answer", sess, declineResult(p, "", result.Outcome, result.Points))
	view.Finished = false
	view.HasPrompt = false
	view.Review = true
	view.Instruction = ui.T("prompt.table.review")
	view.ItemID = p.NounID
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
	for _, mark := range decline.Marks(p, cells, limits) {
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
			Label:        decline.CaseLabel(mark.Slot),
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

func (a *App) noNounsView() View {
	view := a.base()
	view.Kind = "message"
	view.Title = ui.T("activity.decline")
	view.CurrentActivity = a.decliner.Info().ID
	view.MessageTitle = ui.T("message.no_nouns_title")
	view.Message = ui.T("error.no_nouns")
	view.MessageLink = "/settings"
	view.MessageLinkLabel = ui.T("message.settings_link")
	return view
}
