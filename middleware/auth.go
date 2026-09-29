package middleware

import (
	"log"
	"net/http"
	"net/url"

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

func (m *AuthMiddleware) LoadUser(c *fiber.Ctx) error {
	sess, err := m.store.Get(c)
	if err != nil {
		log.Printf("failed to get session: %v", err)
		return c.Next()
	}

	userID, ok := sess.Get("userID").(uint)
	if !ok {
		return c.Next()
	}

	user, err := m.userRepo.FindByID(userID)
	if err != nil {
		log.Printf("failed to load session user: %v", err)
		return c.Next()
	}

	c.Locals("userID", user.ID)
	c.Locals("email", user.Email)

	return c.Next()
}

func (m *AuthMiddleware) RequireAuth(c *fiber.Ctx) error {
	if _, ok := c.Locals("userID").(uint); ok {
		return c.Next()
	}

	// log.Println(c.OriginalURL())

	next := url.QueryEscape(c.OriginalURL())
	loginURL := "/loginPage?next=" + next

	if c.Get("HX-Request") == "true" {
		c.Set("HX-Redirect", "/loginPage")
		return c.SendStatus(http.StatusUnauthorized)
	}

	return c.Redirect(loginURL, http.StatusFound)

}
