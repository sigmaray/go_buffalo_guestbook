package actions

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"

	"go_buffalo_guestbook/models"
)

var adminEntrySeedWords = []string{
	"amber", "atlas", "berry", "brisk", "cedar", "cobalt", "ember", "fern",
	"harbor", "juniper", "lumen", "maple", "meadow", "north", "oak", "river",
	"signal", "spruce", "stone", "summit", "sunrise", "willow",
}

// AdminToolsIndexHandler renders admin utilities for authenticated users.
func AdminToolsIndexHandler(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.HTML("admin/tools/index.plush.html"))
}

// AdminToolsCreateEntriesHandler bulk-creates generated guestbook entries.
func AdminToolsCreateEntriesHandler(c buffalo.Context) error {
	count, err := strconv.Atoi(strings.TrimSpace(c.Param("count")))
	if err != nil {
		return c.Error(http.StatusUnprocessableEntity, fmt.Errorf("invalid count value"))
	}

	if count != 10 && count != 100 {
		return c.Error(http.StatusUnprocessableEntity, fmt.Errorf("unsupported entry count: %d", count))
	}

	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	generator := rand.New(rand.NewSource(time.Now().UnixNano()))

	if err := createGeneratedEntries(tx, generator, count); err != nil {
		return c.Error(http.StatusUnprocessableEntity, err)
	}

	c.Flash().Add("success", fmt.Sprintf("Created %d generated entries.", count))
	return c.Redirect(http.StatusSeeOther, "/admin/tools")
}

// AdminToolsDeleteAllEntriesHandler deletes all guestbook entries.
func AdminToolsDeleteAllEntriesHandler(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	total, err := deleteAllEntries(tx)
	if err != nil {
		return err
	}

	c.Flash().Add("success", fmt.Sprintf("Deleted %d entries.", total))
	return c.Redirect(http.StatusSeeOther, "/admin/tools")
}

func createGeneratedEntries(tx *pop.Connection, generator *rand.Rand, count int) error {
	if count != 10 && count != 100 {
		return fmt.Errorf("unsupported entry count: %d", count)
	}

	for range count {
		entry := generateRandomEntry(generator)

		verrs, err := tx.ValidateAndCreate(entry)
		if err != nil {
			return err
		}
		if verrs.HasAny() {
			return fmt.Errorf("failed to validate generated entry")
		}
	}

	return nil
}

func deleteAllEntries(tx *pop.Connection) (int, error) {
	total, err := tx.Count("entries")
	if err != nil {
		return 0, err
	}

	if err := tx.RawQuery("delete from entries").Exec(); err != nil {
		return 0, err
	}

	return total, nil
}

func generateRandomEntry(generator *rand.Rand) *models.Entry {
	name := titleWords(randomWords(generator, 2))
	message := fmt.Sprintf(
		"%s %s %s.",
		titleWords(randomWords(generator, 2)),
		randomWords(generator, 4),
		randomWords(generator, 3),
	)

	return &models.Entry{
		Name:    name,
		Message: message,
	}
}

func randomWords(generator *rand.Rand, count int) string {
	parts := make([]string, 0, count)
	for range count {
		parts = append(parts, adminEntrySeedWords[generator.Intn(len(adminEntrySeedWords))])
	}
	return strings.Join(parts, " ")
}

func titleWords(value string) string {
	words := strings.Fields(value)
	for i, word := range words {
		r, size := utf8.DecodeRuneInString(word)
		if r == utf8.RuneError && size == 0 {
			continue
		}
		words[i] = string([]rune{toUpperASCII(r)}) + word[size:]
	}
	return strings.Join(words, " ")
}

func toUpperASCII(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - ('a' - 'A')
	}
	return r
}
