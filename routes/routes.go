package routes

import (
	"my-go-fiber/handlers"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"net/http"
)

// New create an instance of Book app routes
func New() *fiber.App {
	app := fiber.New()
	app.Use(cors.New())
	app.Use(logger.New(logger.Config{
		Format:     "${cyan}[${time}] ${white}${pid} ${red}${status} ${blue}[${method}] ${white}${path}\n",
		TimeFormat: "02-Jan-2006",
		TimeZone:   "UTC",
	}))
	config := huma.DefaultConfig("People API", "1.0.0")
	config.Servers = []*huma.Server{
		{
			URL: "http://localhost:3000",
		},
	}
	config.CreateHooks = nil 

	api := humafiber.New(app, config)
	group := huma.NewGroup(api, "/v1")

	huma.Get(group, "/people", handlers.GetAllPeople)
	huma.Get(group, "/people/{id}", handlers.GetPersonById)

	huma.Post(group, "/people", handlers.AddAPerson)

	// or more details to the endpoint
	huma.Register(api, huma.Operation{
		OperationID: "get-book-by-id",
		Method:      http.MethodGet,
		Path:        "/book/{id}",
		Summary:     "Get a book",
		Description: "Get a book by book ID.",
		Tags:        []string{"Books"},
	}, handlers.GetPersonById)



	return app
}
