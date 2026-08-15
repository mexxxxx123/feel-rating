package auth

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/mexxxxx123/fin_manager_fullstack/internal/user"
)

type AuthMiddleware struct {
	store    *session.Store
	userRepo *user.UserRepository
}

func NewAuthMiddleware(store *session.Store, userRepo *user.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		store:    store,
		userRepo: userRepo,
	}
}

func (m *AuthMiddleware) RequireAuth(c *fiber.Ctx) error {
	// проверить запрос
	log.Println("проверка запроса")
	sess, err := m.store.Get(c)
	if err != nil {
		log.Println(err)
		log.Println("ошибка получения ссесии")
		// c.Response().Header.Add("Hx-Redirect", "/loginPage")
		return c.Redirect("/loginPage", http.StatusFound)
	}
	log.Println("получение ссесии прошло успешно")
	userID, ok := sess.Get("userID").(uint)
	if !ok {
		log.Println("Failed to convert userID to uint")
		log.Println("userID:", userID)
		// c.Response().Header.Add("Hx-Redirect", "/loginPage")
		return c.Redirect("/loginPage", http.StatusFound)
	}
	log.Println("User ID:", userID)

	user, err := m.userRepo.FindByID(userID)
	if err != nil {
		log.Println("Failed to find user by ID")
		return c.Redirect("/loginPage", http.StatusFound)
	}

	c.Locals("email", user.Email)

	return c.Next() // передать управление следующему handler
}
