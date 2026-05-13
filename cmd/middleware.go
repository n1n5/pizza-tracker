package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Sesija mora sadržavati userID, a taj ID mora i dalje postojati u bazi podataka, dok je druga provjera u slučaju poput brisanja korisnika dok je još prijavljen. Ako obe provjere prođu, prosljeđuje se dalje u route handler.
func (h *Handler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetSessionString(c, "userID")
		if userID == "" {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}

		_, err := h.users.GetUserByID(userID)

		if err != nil {
			ClearSession(c)
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}

		c.Next()
	}
}
