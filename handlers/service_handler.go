package handlers

import (
	"github.com/gofiber/fiber/v2"
)

func RenderServerStatusPage(c *fiber.Ctx) error {
	return c.Render("servicestatus/servicestatus", fiber.Map{
		"Title":       "Service Status",
		"Description": "Live status of the services running on my home server.",
	}, "layout/base")
}
