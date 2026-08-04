package home

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/gobuffalo/validate"
	"github.com/gobuffalo/validate/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/mexxxxx123/fin_manager_fullstack/pkg/tadapter"
	"github.com/mexxxxx123/fin_manager_fullstack/views"
	"github.com/mexxxxx123/fin_manager_fullstack/views/components"
	"github.com/rs/zerolog"
)

type HomeHandler struct {
	router     fiber.Router
	logger     *zerolog.Logger
	repository *Repository
	store      *session.Store
}

func NewHomeHandler(router fiber.Router, logger *zerolog.Logger, repo *Repository, store *session.Store) {
	h := &HomeHandler{
		router:     router,
		logger:     logger,
		repository: repo,
		store:      store,
	}

	router.Get("/", h.home)
	router.Get("/loginPage", h.loginPage)
	router.Post("/login", h.login)
	router.Post("/logout", h.logout)
}

func (h *HomeHandler) home(c *fiber.Ctx) error {
	// Get the session from the store
	sses, err := h.store.Get(c)
	if err != nil {
		panic(err)
	}
	userEmail := ""
	if email, ok := sses.Get("email").(string); ok {
		userEmail = email
	}
	// Добавляем email в контекст Fiber,
	// чтобы его можно было использовать в шаблонах
	c.Locals("email", userEmail)

	// Рендерим компонент с использованием tadapter
	component := views.Main()
	c.Set("Content-Type", "text/html")
	return component.Render(c.Context(), c.Response().BodyWriter())
}

func (h *HomeHandler) loginPage(c *fiber.Ctx) error {

	// Get the session from the store
	sses, err := h.store.Get(c)
	if err != nil {
		panic(err)
	}
	userEmail := ""
	if email, ok := sses.Get("email").(string); ok {
		userEmail = email
	}
	// Добавляем email в контекст Fiber,
	// чтобы его можно было использовать в шаблонах
	c.Locals("email", userEmail)

	//Рендерим компонент
	component := views.Login()
	return tadapter.Render(c, component, http.StatusOK)
}

func (h *HomeHandler) login(c *fiber.Ctx) error {

	// Получаем данные из формы и валидируем их
	form := SessionInfo{
		Email:    c.FormValue("LoginEmail"),
		Password: c.FormValue("LoginPassword"),
	}
	errors := validate.Validate(
		&validators.EmailIsPresent{
			Name:    "LoginEmail",
			Field:   form.Email,
			Message: "Не задан или введен неверно Email",
		},
		&validators.StringIsPresent{
			Name:    "LoginPassword",
			Field:   form.Password,
			Message: "Не задан пароль",
		},
	)

	// Если есть ошибки валидации, логируем их и
	//  возвращаем уведомление пользователю
	var component templ.Component
	if len(errors.Errors) > 0 {
		for key, value := range errors.Errors {
			for value1 := range value {
				h.logger.Error().Msg(errors.Errors[key][value1])
			}
		}
		component = components.Notification("Введены некорректные данные", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// получаем сессию и сохраняем в ней email и пароль
	sess, err := h.store.Get(c)
	if err != nil {
		panic(err)
	}
	sess.Set("email", form.Email)
	sess.Set("password", form.Password)

	// Логируем email и пароль для отладки
	if name, ok := sess.Get("password").(string); ok {
		h.logger.Info().Msg(name)
	}
	if name, ok := sess.Get("email").(string); ok {
		h.logger.Info().Msg(name)
	}

	// Сохраняем сессию и проверяем email и пароль
	if err := sess.Save(); err != nil {
		panic(err)
	}
	if form.Email == "a@a.ru" && form.Password == "1" {
		c.Response().Header.Add("Hx-Redirect", "/")
		return c.Redirect("/", http.StatusOK)
	}

	c.Response().Header.Add("Hx-Redirect", "/")
	return c.Redirect("/", http.StatusOK)
}

func (h *HomeHandler) logout(c *fiber.Ctx) error {
	//получаем сессию и удаляем из нее email и пароль
	sess, err := h.store.Get(c)
	if err != nil {
		panic(err)
	}
	sess.Delete("email")
	sess.Delete("password")

	//сохраняем сессию и перенаправляем пользователя на страницу входа
	if err := sess.Save(); err != nil {
		panic(err)
	}

	c.Response().Header.Add("Hx-Redirect", "/loginPage")
	return c.Redirect("/loginPage", http.StatusOK)

}
