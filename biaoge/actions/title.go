package actions

import (
	"biaoge/models"
	"fmt"
	"net/http"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/x/responder"
)

var title_query string = "visible IS NOT NULL AND visible != '' AND title LIKE ?"

func TitleHandler(c buffalo.Context) error {
	query := c.Param("title")
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return fmt.Errorf("no transaction found")
	}

	works := &models.Works{}

	// Paginate results. Params "page" and "per_page" control pagination.
	// Default values are "page=1" and "per_page=20".
	q := tx.Where(title_query, "%"+query+"%").PaginateFromParams(c.Params())

	// Retrieve all Works from the DB
	if err := q.All(works); err != nil {
		return err
	}

	return responder.Wants("html", func(c buffalo.Context) error {
		// Add the paginator to the context so it can be used in the template.
		c.Set("pagination", q.Paginator)

		c.Set("works", works)
		return c.Render(http.StatusOK, r.HTML("works/index.plush.html"))
	}).Wants("json", func(c buffalo.Context) error {
		return c.Render(200, r.JSON(works))
	}).Wants("xml", func(c buffalo.Context) error {
		return c.Render(200, r.XML(works))
	}).Respond(c)
}
