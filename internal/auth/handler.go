package auth

import (
	"net/http"
	"net/url"
	"strings"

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

type AuthHandler struct {
	Logger  *zerolog.Logger
	Service *AuthService
	Store   *session.Store
}

type AuthHandlerDeps struct {
	Logger  *zerolog.Logger
	Service *AuthService
	Store   *session.Store
}

func NewAuthHandler(deps AuthHandlerDeps) *AuthHandler {
	return &AuthHandler{
		Logger:  deps.Logger,
		Service: deps.Service,
		Store:   deps.Store,
	}
}

func (h *AuthHandler) RegisterPage(c *fiber.Ctx) error {
	//Рендерим компонент
	component := views.Register()
	return tadapter.Render(c, component, http.StatusOK)
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	// Получаем данные из формы и валидируем их
	form := UserInput{
		Email:    c.FormValue("RegisterEmail"),
		Password: c.FormValue("RegisterPassword"),
	}
	errors := validate.Validate(
		&validators.EmailIsPresent{
			Name:    "RegisterEmail",
			Field:   form.Email,
			Message: "Не задан или введен неверно Email",
		},
		&validators.StringIsPresent{
			Name:    "RegisterPassword",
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
				h.Logger.Error().Msg(errors.Errors[key][value1])
			}
		}
		component = components.Notification("Введены некорректные данные", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	// Регистируем пользователя через сервис
	// добавить норм обработку ошибок , чтобы выводить сообщение юзеру
	user, err := h.Service.RegisterUser(form.Email, form.Password)
	if err != nil {
		h.Logger.Error().Msg(err.Error())
		component = components.Notification("Ошибка регистрации", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}

	// получаем сессию и сохраняем в ней userID
	sess, err := h.Store.Get(c)
	if err != nil {
		panic(err)
	}
	sess.Set("userID", user.ID)

	h.Logger.Info().Msgf("User registered: %v", user.ID)

	// Сохраняем сессию и проверяем email и пароль
	if err := sess.Save(); err != nil {
		panic(err)
	}

	c.Response().Header.Add("Hx-Redirect", "/")
	return c.Redirect("/", http.StatusOK)
}

func (h *AuthHandler) LoginPage(c *fiber.Ctx) error {
	next := c.Query("next")

	//Рендерим компонент
	component := views.Login(next)
	return tadapter.Render(c, component, http.StatusOK)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {

	// Получаем данные из формы и валидируем их
	form := UserInput{
		Email:    c.FormValue("LoginEmail"),
		Password: c.FormValue("LoginPassword"),
		Next:     safeNext(c.FormValue("next")),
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
				h.Logger.Error().Msg(errors.Errors[key][value1])
			}
		}
		component = components.Notification("Введены некорректные данные", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusBadRequest)
	}

	user, err := h.Service.LoginUser(form.Email, form.Password)
	if err != nil {
		h.Logger.Error().Msg(err.Error())
		component = components.Notification("Ошибка входа", components.NotificationFail)
		return tadapter.Render(c, component, http.StatusInternalServerError)
	}
	h.Logger.Info().Msgf("User logged in: %v", user.ID)

	// получаем сессию и сохраняем в ней email и пароль
	sess, err := h.Store.Get(c)
	if err != nil {
		panic(err)
	}
	sess.Set("userID", user.ID)

	// Логируем userID для отладки
	// userID, ok := sess.Get("userID").(uint)
	// if !ok {
	// 	h.Logger.Error().Msg("ошибка получения userID из сессии при логине")
	// }
	// h.Logger.Info().Msgf("User ID: %d", userID)
	// Сохраняем сессию и проверяем email и пароль
	if err := sess.Save(); err != nil {
		panic(err)
	}

	c.Response().Header.Add("Hx-Redirect", form.Next)
	return c.Redirect(form.Next, http.StatusOK)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	//получаем сессию и удаляем из нее userID
	sess, err := h.Store.Get(c)
	if err != nil {
		panic(err)
	}
	sess.Delete("userID")

	//сохраняем сессию и перенаправляем пользователя на страницу входа
	if err := sess.Save(); err != nil {
		panic(err)
	}

	c.Response().Header.Add("Hx-Redirect", "/loginPage")
	return c.Redirect("/loginPage", http.StatusOK)

}

// func safeNext(next string) string {
// 	switch next {
// 	case "/createCardPage":
// 		return next
// 	default:
// 		return "/"
// 	}
// }

func safeNext(next string) string {
	u, err := url.ParseRequestURI(next)
	if err != nil {
		return "/"
	}

	// Разрешаем только абсолютный путь внутри нашего сайта.
	// Блокируем https://evil.com и //evil.com.
	if !strings.HasPrefix(u.Path, "/") ||
		strings.HasPrefix(u.Path, "//") ||
		u.Scheme != "" ||
		u.Host != "" {
		return "/"
	}

	return u.RequestURI()
}
