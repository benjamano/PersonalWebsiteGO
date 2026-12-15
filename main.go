package main

import (
	"PersonalWebsiteGO/background"
	"PersonalWebsiteGO/config"
	"PersonalWebsiteGO/handlers"
	"PersonalWebsiteGO/middleware"
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

// renderTimePlaceholder is written into the footer by the layout and replaced
// by requestTimer once the whole response (handler + template) has been built.
var renderTimePlaceholder = []byte("__RENDER_TIME__")

// requestTimer times the full request, including template rendering, and
// writes the result into HTML responses in place of renderTimePlaceholder.
func requestTimer(c *fiber.Ctx) error {
	start := time.Now()
	err := c.Next()

	// Only touch HTML: calling Body() on a streamed static file (e.g. a video)
	// would read the whole file into memory.
	if !strings.HasPrefix(string(c.Response().Header.ContentType()), fiber.MIMETextHTML) {
		return err
	}
	body := c.Response().Body()
	if bytes.Contains(body, renderTimePlaceholder) {
		elapsed := fmt.Sprintf("%.2f ms", float64(time.Since(start).Microseconds())/1000)
		c.Response().SetBodyRaw(bytes.Replace(body, renderTimePlaceholder, []byte(elapsed), 1))
	}
	return err
}

// page describes a public page: its route, template and the text used for the
// <title>, meta description and social previews. Pages with InSitemap set are
// listed in /sitemap.xml.
type page struct {
	Path        string
	View        string
	Title       string
	Description string
	InSitemap   bool
}

var pages = []page{
	{"/", "index", "Projects & Work",
		"Ben Mercer's portfolio: web and software projects, laser tag arena upgrades and social media work.", true},
	{"/projects/websites", "projects/websites", "Web & Software Projects",
		"Software I've built, including Lanyard (a CRM and staff management system), a real-time laser tag scoreboard and a Discord bot.", true},
	{"/projects/lasertag", "projects/lasertag", "Laser Tag Arena",
		"Repairs, lighting and before-and-after makeovers from a laser tag arena: hardware fixes, UV art, projectors and effects.", true},
	{"/projects/socialmedia", "projects/socialmedia", "Social Media",
		"Social media campaigns and posts I designed for a family entertainment centre.", true},
	{"/projects/portfolio", "projects/portfolio", "Portfolio", "", false},
	{"/projects/software", "projects/software", "Software Development", "", false},
}

func siteURL() string {
	if u := os.Getenv("SITE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://benjaminmercer.co.uk"
}

func sitemap(c *fiber.Ctx) error {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	urls := []string{}
	for _, p := range pages {
		if p.InSitemap {
			urls = append(urls, p.Path)
		}
	}
	urls = append(urls, "/projects/blogs")
	for _, u := range urls {
		b.WriteString("  <url><loc>" + siteURL() + u + "</loc></url>\n")
	}
	b.WriteString("</urlset>\n")
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationXMLCharsetUTF8)
	return c.SendString(b.String())
}

func robots(c *fiber.Ctx) error {
	return c.SendString("User-agent: *\nDisallow: /api/\nDisallow: /logs\n\nSitemap: " + siteURL() + "/sitemap.xml\n")
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	if err := config.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer config.CloseDatabase()

	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
		// Makes the SiteURL and Path locals below available to every template.
		PassLocalsToViews: true,
	})

	engine.Reload(true)

	app.Use(requestTimer)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("SiteURL", siteURL())
		c.Locals("Path", c.Path())
		return c.Next()
	})

	app.Static("/static", "./static")
	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "public, max-age=604800")
		return c.SendFile("./static/favicon.ico")
	})
	app.Get("/robots.txt", robots)
	app.Get("/sitemap.xml", sitemap)

	for _, p := range pages {
		p := p
		app.Get(p.Path, func(c *fiber.Ctx) error {
			return c.Render(p.View, fiber.Map{"Title": p.Title, "Description": p.Description}, "layout/base")
		})
	}

	app.Get("/logs", middleware.AuthMiddleware, handlers.RenderLogsPage)

	app.Get("/projects/blogs", handlers.RenderBlogsPage)

	app.Post("/api/auth/login", handlers.Login)
	app.Get("/api/auth/check", middleware.AuthMiddleware, handlers.CheckAuth)

	app.Get("/api/blogs", handlers.GetAllBlogs)
	app.Get("/api/blogs/:id", handlers.GetBlogByID)

	app.Post("/api/blogs", middleware.AuthMiddleware, handlers.CreateBlog)
	app.Put("/api/blogs/:id", middleware.AuthMiddleware, handlers.UpdateBlog)
	app.Delete("/api/blogs/:id", middleware.AuthMiddleware, handlers.DeleteBlog)

	app.Get("/api/minecraft/status", handlers.Status)
	app.Get("/api/minecraft/playerlist", handlers.PlayerList)
	app.Get("/api/minecraft/sendmessage", handlers.SendMessage)
	app.Get("/api/minecraft/playtime", handlers.GetPlaytime)

	app.Get("/other/servicestatus", handlers.RenderServerStatusPage)

	app.Get("/api/proxmox/vmstatus", handlers.AllVMStatus)
	app.Get("/api/proxmox/getvmstatus", handlers.GetVMStatus)
	app.Get("/api/proxmox/getvmdetailedstatus", handlers.GetVMDetailedStatus)

	app.Get("/api/ip/currentpublicip", handlers.GetCurrentPublicIp)

	fmt.Println("Server starting on http://localhost:3000")

	background.StartPlaytimeChecker()

	fmt.Println("Background playtime checker started.")

	background.StartPublicIpValidator()

	fmt.Println("Background public IP validator started.")

	background.StartDatabaseBackups()

	fmt.Println("Background database backups started.")

	app.Listen("0.0.0.0:3000")
}
