package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/activity/prefix"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/grade"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/profile"
	"github.com/NicolasZamoraLeiva/aplicacion-idiomas/internal/ui"
)

func (a *App) handlePrefixGET(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.showPrefix(w, r, false)
}

func (a *App) handlePrefixPOST(w http.ResponseWriter, r *http.Request) {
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
		a.showPrefix(w, r, fragment)
		return
	}
	sess, err := profile.LoadSession(r.Context(), a.profile, sessionID)
	if err != nil || sess.Activity != a.prefixes.Info().ID {
		a.showPrefix(w, r, fragment)
		return
	}
	row, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok || row.ItemID != itemID {
		a.showPrefix(w, r, fragment)
		return
	}
	prompt, err := prefix.Unmarshal(row.AcceptedJSON)
	if err != nil {
		a.fail(w, err)
		return
	}
	settings, err := a.activitySettings(r.Context(), a.prefixes.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	if r.FormValue("continue") == "1" {
		if sess.Finished {
			a.render(w, a.prefixScore(sess), fragment)
			return
		}
		a.showNextPrefix(w, r, fragment, sess, settings)
		return
	}
	if row.Answered || sess.Finished {
		a.render(w, a.prefixReview(sess, prompt, prefixCells(row), gradeLimits(settings)), fragment)
		return
	}
	cells := map[string]string{}
	for _, line := range prompt.Rows {
		cells[line.Slot] = r.FormValue("cell_" + line.Slot)
	}
	result := a.prefixes.Grade(prompt, prefix.Submission{Cells: cells}, gradeLimits(settings))
	updated, recorded, err := profile.RecordAnswer(r.Context(), a.profile, sess, prompt.FamilyID, profile.Attempt{
		PromptText: prompt.Summary,
		Given:      prefix.DisplayGiven(prompt, cells),
		Distance:   result.Distance,
		Points:     result.Points,
		Outcome:    result.Outcome,
	}, sess.Mode == "quiz" && sess.Asked+1 >= sess.QuestionCount)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !recorded {
		fresh, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID)
		if err != nil {
			a.fail(w, err)
			return
		}
		stored := cells
		if ok {
			stored = prefixCells(fresh)
		}
		a.render(w, a.prefixReview(updated, prompt, stored, gradeLimits(settings)), fragment)
		return
	}
	if err := a.savePrefixCells(r.Context(), updated.ID, cells); err != nil {
		a.fail(w, err)
		return
	}
	a.render(w, a.prefixReview(updated, prompt, cells, gradeLimits(settings)), fragment)
}

func (a *App) showPrefix(w http.ResponseWriter, r *http.Request, fragment bool) {
	settings, err := a.activitySettings(r.Context(), a.prefixes.Info().ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	sess, err := a.ensurePrefixSession(r.Context(), settings)
	if err != nil {
		a.fail(w, err)
		return
	}
	if row, ok, err := profile.CurrentPrompt(r.Context(), a.profile, sess.ID); err != nil {
		a.fail(w, err)
		return
	} else if ok && row.Answered {
		prompt, err := prefix.Unmarshal(row.AcceptedJSON)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.render(w, a.prefixReview(sess, prompt, prefixCells(row), gradeLimits(settings)), fragment)
		return
	}
	prompt, err := a.ensurePrefixPrompt(r.Context(), sess, settings)
	if errors.Is(err, prefix.ErrNone) {
		a.render(w, a.noPrefixesView(), fragment)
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
	a.render(w, a.prefixView(fresh, prompt, settings), fragment)
}

func (a *App) showNextPrefix(w http.ResponseWriter, r *http.Request, fragment bool, sess profile.Session, settings map[string]string) {
	prompt, err := a.ensurePrefixPrompt(r.Context(), sess, settings)
	if errors.Is(err, prefix.ErrNone) {
		a.render(w, a.noPrefixesView(), fragment)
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
	a.render(w, a.prefixView(fresh, prompt, settings), fragment)
}

func (a *App) ensurePrefixSession(ctx context.Context, settings map[string]string) (profile.Session, error) {
	mode := settings["mode"]
	if mode != "quiz" {
		mode = "instant"
	}
	id := a.prefixes.Info().ID
	if sess, ok, err := profile.FindOpen(ctx, a.profile, id, mode); err != nil || ok {
		return sess, err
	}
	questions := 0
	if mode == "quiz" {
		questions = atoi(settings["quiz_size"], 10)
		if questions < 1 {
			questions = 1
		}
	}
	return profile.CreateSession(ctx, a.profile, id, mode, questions)
}

func (a *App) ensurePrefixPrompt(ctx context.Context, sess profile.Session, settings map[string]string) (prefix.Prompt, error) {
	if row, ok, err := profile.CurrentPrompt(ctx, a.profile, sess.ID); err != nil {
		return prefix.Prompt{}, err
	} else if ok && !row.Answered {
		return prefix.Unmarshal(row.AcceptedJSON)
	}
	exclude, err := profile.AttemptItemIDs(ctx, a.profile, sess.ID)
	if err != nil {
		return prefix.Prompt{}, err
	}
	prompt, err := a.prefixes.Next(prefix.Request{
		UserLang:   settings["user_lang"],
		TargetLang: settings["target_lang"],
		Exercise:   settings["exercise"],
		Band:       atoi(settings["difficulty"], 0),
		Exclude:    exclude,
	})
	if err != nil {
		return prefix.Prompt{}, err
	}
	raw, err := prompt.Marshal()
	if err != nil {
		return prefix.Prompt{}, err
	}
	err = profile.SavePrompt(ctx, a.profile, profile.Prompt{
		SessionID:    sess.ID,
		ItemID:       prompt.FamilyID,
		PromptLang:   prompt.TargetLang,
		AnswerLang:   prompt.UserLang,
		Text:         prompt.Summary,
		Input:        prompt.Kind,
		ChoicesJSON:  "{}",
		AcceptedJSON: raw,
	})
	return prompt, err
}

func (a *App) prefixView(sess profile.Session, p prefix.Prompt, _ map[string]string) View {
	view := a.prefixBase(sess)
	view.HasPrompt = true
	view.Word = p.Base
	view.Instruction = p.Instruction
	view.ItemID = p.FamilyID
	view.PrefixMode = p.Kind == prefix.KindPrefix
	view.PromptBCP47 = bcp(p.TargetLang)
	view.AnswerBCP47 = bcp(p.UserLang)
	view.PromptLanguage = ui.T("lang." + p.TargetLang)
	view.AnswerLanguage = ui.T("lang." + p.UserLang)
	if sess.Mode == "quiz" {
		view.PromptProgress = fmt.Sprintf(ui.T("prompt.question"), sess.Asked+1, sess.QuestionCount)
	} else {
		view.PromptProgress = ui.T("prompt.instant")
	}
	for _, row := range p.Rows {
		view.Table = append(view.Table, cellView{
			Slot: row.Slot,
			Show: row.Show,
			Base: row.Base,
		})
	}
	return view
}

func (a *App) prefixReview(sess profile.Session, p prefix.Prompt, cells map[string]string, limits grade.Limits) View {
	result := a.prefixes.Grade(p, prefix.Submission{Cells: cells}, limits)
	view := a.prefixBase(sess)
	view.Review = true
	view.HasResult = true
	view.Outcome = result.Outcome
	view.OutcomeLabel = outcomeLabel(result.Outcome)
	view.Points = formatScore(result.Points)
	view.Instruction = ui.T("prompt.table.review")
	view.ItemID = p.FamilyID
	view.AnswerBCP47 = bcp(p.TypedLang())
	cueLang := p.TargetLang
	if p.Kind == prefix.KindPrefix {
		cueLang = p.UserLang
	}
	view.CueBCP47 = bcp(cueLang)
	view.CueHeading = ui.T("lang." + cueLang)
	if sess.Mode == "quiz" {
		view.ShowScore = true
		view.PromptProgress = fmt.Sprintf(ui.T("prompt.question"), sess.Asked, sess.QuestionCount)
		view.Progress = fmt.Sprintf(ui.T("result.running"), sess.Asked, sess.QuestionCount, formatScore(sess.Score))
	}
	if sess.Finished {
		view.ContinueLabel = ui.T("prompt.prefix.score")
	} else {
		view.ContinueLabel = ui.T("prompt.prefix.next")
	}
	for _, mark := range prefix.Marks(p, cells, limits) {
		view.Table = append(view.Table, cellView{
			Slot:         mark.Slot,
			Cue:          mark.Cue,
			Given:        mark.Given,
			Expected:     mark.Expected,
			Outcome:      mark.Outcome,
			OutcomeLabel: outcomeLabel(mark.Outcome),
		})
	}
	return view
}

func (a *App) prefixScore(sess profile.Session) View {
	view := a.prefixBase(sess)
	view.Finished = true
	view.ShowScore = true
	view.Total = formatScore(sess.Score)
	view.Max = strconv.Itoa(sess.QuestionCount)
	view.Percent = percent(sess.Score, sess.QuestionCount)
	return view
}

func (a *App) prefixBase(sess profile.Session) View {
	view := a.base()
	view.Kind = "play"
	view.Layout = "prefix"
	view.Title = ui.T("activity.prefix")
	view.CurrentActivity = a.prefixes.Info().ID
	view.SessionID = sess.ID
	return view
}

func (a *App) noPrefixesView() View {
	view := a.base()
	view.Kind = "message"
	view.Title = ui.T("activity.prefix")
	view.CurrentActivity = a.prefixes.Info().ID
	view.MessageTitle = ui.T("message.no_prefixes_title")
	view.Message = ui.T("error.no_prefixes")
	view.MessageLink = "/settings"
	view.MessageLinkLabel = ui.T("message.settings_link")
	return view
}

func (a *App) savePrefixCells(ctx context.Context, sessionID int64, cells map[string]string) error {
	raw, err := json.Marshal(struct {
		Cells map[string]string `json:"cells"`
	}{Cells: cells})
	if err != nil {
		return err
	}
	return profile.UpdateChoices(ctx, a.profile, sessionID, string(raw))
}

func prefixCells(row profile.Prompt) map[string]string {
	var stored struct {
		Cells map[string]string `json:"cells"`
	}
	if err := json.Unmarshal([]byte(row.ChoicesJSON), &stored); err != nil || stored.Cells == nil {
		return map[string]string{}
	}
	return stored.Cells
}
