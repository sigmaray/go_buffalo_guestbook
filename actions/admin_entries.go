package actions

import (
	"fmt"
	"net/http"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/x/responder"

	"go_buffalo_guestbook/models"
)

// AdminIndexHandler redirects /admin/ to the admin entries list.
func AdminIndexHandler(c buffalo.Context) error {
	return c.Redirect(http.StatusFound, "/admin/entries")
}

// AdminEntriesResource is the admin resource for the Entry model.
// Path: /admin/entries
// View Template Folder: /templates/admin/entries/
type AdminEntriesResource struct {
	buffalo.Resource
}

// List gets all Entries. This function is mapped to the path
// GET /admin/entries
func (v AdminEntriesResource) List(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	entries := &models.Entries{}
	q := tx.PaginateFromParams(c.Params()).Order("created_at desc")

	if err := q.All(entries); err != nil {
		return err
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		c.Set("pagination", q.Paginator)
		c.Set("entries", entries)
		return c.Render(http.StatusOK, r.HTML("admin/entries/index.plush.html"))
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(200, r.JSON(entries))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(200, r.XML(entries))
	}).Respond(c)
}

// Show gets the data for one Entry. This function is mapped to
// the path GET /admin/entries/{entry_id}
func (v AdminEntriesResource) Show(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	entry := &models.Entry{}

	if err := tx.Find(entry, c.Param("admin_entry_id")); err != nil {
		return c.Error(http.StatusNotFound, err)
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		c.Set("entry", entry)
		return c.Render(http.StatusOK, r.HTML("admin/entries/show.plush.html"))
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(200, r.JSON(entry))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(200, r.XML(entry))
	}).Respond(c)
}

// New renders the form for creating a new Entry.
// This function is mapped to the path GET /admin/entries/new
func (v AdminEntriesResource) New(c buffalo.Context) error {
	c.Set("entry", &models.Entry{})
	return c.Render(http.StatusOK, r.HTML("admin/entries/new.plush.html"))
}

// Create adds a Entry to the DB. This function is mapped to the
// path POST /admin/entries
func (v AdminEntriesResource) Create(c buffalo.Context) error {
	entry := &models.Entry{}

	if err := c.Bind(entry); err != nil {
		return err
	}

	populateEntryRequestMetadata(entry, c.Request())

	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	verrs, err := tx.ValidateAndCreate(entry)
	if err != nil {
		return err
	}

	if verrs.HasAny() {
		return responder.Wants("html", func(c buffalo.Context) error {
			c.Set("errors", verrs)
			c.Set("entry", entry)
			return c.Render(http.StatusUnprocessableEntity, r.HTML("admin/entries/new.plush.html"))
		}).Wants("json", func(c buffalo.Context) error {
			return c.Render(http.StatusUnprocessableEntity, r.JSON(verrs))
		}).Wants("xml", func(c buffalo.Context) error {
			return c.Render(http.StatusUnprocessableEntity, r.XML(verrs))
		}).Respond(c)
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		c.Flash().Add("success", T.Translate(c, "entry.created.success"))
		return c.Redirect(http.StatusSeeOther, "/admin/entries/%v", entry.ID)
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(http.StatusCreated, r.JSON(entry))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(http.StatusCreated, r.XML(entry))
	}).Respond(c)
}

// Edit renders a edit form for a Entry. This function is
// mapped to the path GET /admin/entries/{entry_id}/edit
func (v AdminEntriesResource) Edit(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	entry := &models.Entry{}

	if err := tx.Find(entry, c.Param("admin_entry_id")); err != nil {
		return c.Error(http.StatusNotFound, err)
	}

	c.Set("entry", entry)
	return c.Render(http.StatusOK, r.HTML("admin/entries/edit.plush.html"))
}

// Update changes a Entry in the DB. This function is mapped to
// the path PUT /admin/entries/{entry_id}
func (v AdminEntriesResource) Update(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	entry := &models.Entry{}

	if err := tx.Find(entry, c.Param("admin_entry_id")); err != nil {
		return c.Error(http.StatusNotFound, err)
	}

	if err := c.Bind(entry); err != nil {
		return err
	}

	verrs, err := tx.ValidateAndUpdate(entry)
	if err != nil {
		return err
	}

	if verrs.HasAny() {
		return responder.Wants("html", func(c buffalo.Context) error {
			c.Set("errors", verrs)
			c.Set("entry", entry)
			return c.Render(http.StatusUnprocessableEntity, r.HTML("admin/entries/edit.plush.html"))
		}).Wants("json", func(c buffalo.Context) error {
			return c.Render(http.StatusUnprocessableEntity, r.JSON(verrs))
		}).Wants("xml", func(c buffalo.Context) error {
			return c.Render(http.StatusUnprocessableEntity, r.XML(verrs))
		}).Respond(c)
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		c.Flash().Add("success", T.Translate(c, "entry.updated.success"))
		return c.Redirect(http.StatusSeeOther, "/admin/entries/%v", entry.ID)
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(http.StatusOK, r.JSON(entry))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(http.StatusOK, r.XML(entry))
	}).Respond(c)
}

// Destroy deletes a Entry from the DB. This function is mapped
// to the path DELETE /admin/entries/{entry_id}
func (v AdminEntriesResource) Destroy(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	entry := &models.Entry{}

	if err := tx.Find(entry, c.Param("admin_entry_id")); err != nil {
		return c.Error(http.StatusNotFound, err)
	}

	if err := tx.Destroy(entry); err != nil {
		return err
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		c.Flash().Add("success", T.Translate(c, "entry.destroyed.success"))
		return c.Redirect(http.StatusSeeOther, "/admin/entries")
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(http.StatusOK, r.JSON(entry))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(http.StatusOK, r.XML(entry))
	}).Respond(c)
}
