package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

// handleBasics renders every family member's basics (milestone 06), in the
// order a new trip gets them: members by id (the seeded Family bucket has the
// highest, so it comes last), and each member's basics by position. ?edit=ID opens one row
// for editing.
func (app *application) handleBasics(w http.ResponseWriter, r *http.Request) {
	sections, edit, err := app.basicsPage(r.Context(), view.BasicEdit{ID: editParam(r)})
	if err != nil {
		app.serverError(w, "load basics", err)
		return
	}
	app.render(w, r, http.StatusOK, view.BasicsPage(sections, edit))
}

// basicsPage loads the sections. edit is the row to show in edit mode; it is
// dropped if the basic no longer exists, and its fields start at the basic's
// own values unless edit already carries what was submitted.
func (app *application) basicsPage(ctx context.Context, edit view.BasicEdit) ([]view.MemberBasics, view.BasicEdit, error) {
	members, err := app.queries.ListFamilyMembers(ctx)
	if err != nil {
		return nil, edit, err
	}
	basics, err := app.queries.ListBasicItems(ctx)
	if err != nil {
		return nil, edit, err
	}
	found := view.BasicEdit{}
	sections := make([]view.MemberBasics, len(members))
	for i, m := range members {
		sections[i] = view.MemberBasics{ID: m.ID, Name: m.Name}
		for _, b := range basics {
			if b.FamilyMemberID != m.ID {
				continue
			}
			sections[i].Basics = append(sections[i].Basics, packing.Basic{ID: b.ID, Name: b.Name, PerDay: b.PerDay, Fixed: b.Fixed})
			if b.ID == edit.ID {
				found = edit
				if !found.Submitted {
					found.Name, found.PerDay, found.Fixed = b.Name, view.FieldValue(b.PerDay), view.FieldValue(b.Fixed)
				}
			}
		}
	}
	return sections, found, nil
}

// handleSaveBasic saves a basic's name and its daily and extra quantity (06/S2,
// 06/S3, 06/S8, 06/S11). An empty quantity field counts as 0. A refused value
// re-renders the page with the row still open and the message (06/S7, 06/S9, 06/S12).
// A basic that is already gone is not an error (06/R5): the page is shown as it
// is.
func (app *application) handleSaveBasic(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.Redirect(w, r, view.BasicsURL, http.StatusSeeOther)
		return
	}
	form := view.BasicEdit{
		ID:        id,
		Submitted: true,
		Name:      strings.TrimSpace(r.PostFormValue("name")),
		PerDay:    strings.TrimSpace(r.PostFormValue("per_day")),
		Fixed:     strings.TrimSpace(r.PostFormValue("fixed")),
	}
	sections, form, err := app.basicsPage(r.Context(), form)
	if err != nil {
		app.serverError(w, "load basics", err)
		return
	}
	// The page drops an edit for a basic that is gone (06/R5).
	if form.ID == 0 {
		http.Redirect(w, r, view.BasicsURL, http.StatusSeeOther)
		return
	}
	member := sectionOf(sections, id)
	perDay, fixed, errs := packing.ValidateBasic(basicInput(form), member.Name, member.Basics, id)
	if len(errs) > 0 {
		app.refuseBasic(w, r, sections, form, errs)
		return
	}

	rows, err := app.queries.UpdateBasicItem(r.Context(), db.UpdateBasicItemParams{
		Name:    form.Name,
		NameKey: packing.ItemKey(form.Name),
		PerDay:  perDay,
		Fixed:   fixed,
		ID:      id,
	})
	// A unique violation is the other parent saving the same name at the same
	// moment: refuse it like any duplicate.
	if db.IsUniqueViolation(err) {
		app.refuseBasic(w, r, sections, form, []string{packing.AlreadyHas(member.Name, form.Name)})
		return
	}
	if err != nil {
		app.serverError(w, "update basic", err)
		return
	}
	if rows == 0 {
		http.Redirect(w, r, view.BasicsURL, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, view.BasicURL(id), http.StatusSeeOther)
}

func (app *application) refuseBasic(w http.ResponseWriter, r *http.Request, sections []view.MemberBasics, form view.BasicEdit, errs []string) {
	form.Errors = errs
	app.render(w, r, http.StatusUnprocessableEntity, view.BasicsPage(sections, form))
}

// sectionOf is the section of the family member who owns basic id.
func sectionOf(sections []view.MemberBasics, id int64) view.MemberBasics {
	for _, m := range sections {
		for _, b := range m.Basics {
			if b.ID == id {
				return m
			}
		}
	}
	return view.MemberBasics{}
}

func basicInput(form view.BasicEdit) packing.BasicInput {
	return packing.BasicInput{Name: form.Name, PerDay: form.PerDay, Fixed: form.Fixed}
}

// handleAddBasic adds a basic last in a family member's list (06/S4). It takes
// the same three fields as the edit form (06/R2) and follows the same rules (06/S7,
// 06/S9, 06/S10). A refused add re-renders the page with the message under that
// member's form.
func (app *application) handleAddBasic(w http.ResponseWriter, r *http.Request) {
	memberID, err := pathID(r, "memberID")
	if err != nil {
		app.render(w, r, http.StatusNotFound, view.NotFound("Family member not found"))
		return
	}
	sections, _, err := app.basicsPage(r.Context(), view.BasicEdit{})
	if err != nil {
		app.serverError(w, "load basics", err)
		return
	}
	i := slices.IndexFunc(sections, func(m view.MemberBasics) bool { return m.ID == memberID })
	if i < 0 {
		app.render(w, r, http.StatusNotFound, view.NotFound("Family member not found"))
		return
	}

	form := view.BasicEdit{
		Submitted: true,
		Name:      strings.TrimSpace(r.PostFormValue("name")),
		PerDay:    strings.TrimSpace(r.PostFormValue("per_day")),
		Fixed:     strings.TrimSpace(r.PostFormValue("fixed")),
	}
	perDay, fixed, errs := packing.ValidateBasic(basicInput(form), sections[i].Name, sections[i].Basics, 0)
	if len(errs) > 0 {
		form.Errors = errs
		sections[i].Form = form
		app.render(w, r, http.StatusUnprocessableEntity, view.BasicsPage(sections, view.BasicEdit{}))
		return
	}
	err = app.queries.CreateBasicItem(r.Context(), db.CreateBasicItemParams{
		FamilyMemberID: memberID,
		Name:           form.Name,
		NameKey:        packing.ItemKey(form.Name),
		PerDay:         perDay,
		Fixed:          fixed,
	})
	// A unique violation is a double-tapped Add: the first request already
	// saved the basic, so treat it as success.
	if err != nil && !db.IsUniqueViolation(err) {
		app.serverError(w, "create basic", err)
		return
	}
	http.Redirect(w, r, view.MemberBasicsURL(memberID), http.StatusSeeOther)
}

// handleRemoveBasic removes a basic, with no confirmation (06/Q3). A basic that
// is already gone (a double tap, or the other parent) leaves the page as it
// is (06/R5).
func (app *application) handleRemoveBasic(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.Redirect(w, r, view.BasicsURL, http.StatusSeeOther)
		return
	}
	memberID, err := app.queries.DeleteBasicItem(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Redirect(w, r, view.BasicsURL, http.StatusSeeOther)
		return
	}
	if err != nil {
		app.serverError(w, "delete basic", err)
		return
	}
	http.Redirect(w, r, view.MemberBasicsURL(memberID), http.StatusSeeOther)
}
