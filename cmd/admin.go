package main

import (
	"fmt"
	"net/http"
	"pizza-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

// Podaci koji se prosljeđuju HTML templates.
type LoginData struct {
	Error string
}
type AdminDashboardData struct {
	Orders   []models.Order
	Statuses []string
	Username string
}

// Prikazuje formu za prijavu s praznom porukom o grešci.
func (h *Handler) HandleLoginGet(c *gin.Context) {
	c.HTML(http.StatusOK, "login.tmpl", LoginData{})
}

// Veže i validira formu, autentificira korisnika, zatim sprema korisnički ID i korisničko ime u sesiju prije preusmjeravanja na dashboard.
func (h *Handler) HandleLoginPost(c *gin.Context) {
	var form struct {
		Username string `form:"username" binding:"required,min=3,max=50"`
		Password string `form:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusOK, "login.tmpl", LoginData{Error: "Invalid input: " + err.Error()})
		return
	}

	user, err := h.users.AuthenticateUser(form.Username, form.Password)

	if err != nil {
		c.HTML(http.StatusOK, "login.tmpl", LoginData{Error: "Invalid credentials"})
		return
	}

	SetSessionValue(c, "userID", fmt.Sprintf("%v", user.ID))
	SetSessionValue(c, "username", user.Username)
	c.Redirect(http.StatusSeeOther, "/admin")
}

// Briše sve podatke iz sesije i vraća korisnika na stranicu za prijavu.
func (h *Handler) HandleLogout(c *gin.Context) {
	if err := ClearSession(c); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusSeeOther, "/login")
}

// Dohvaća sve narudžbe, prvo najnovije, i prikazuje dashboard.
func (h *Handler) ServeAdminDashboard(c *gin.Context) {
	orders, err := h.orders.GetAllOrders()

	if err != nil {
		c.String(http.StatusInternalServerError, "Error fetching orders")
		return
	}

	username := GetSessionString(c, "username")

	c.HTML(http.StatusOK, "admin.tmpl", AdminDashboardData{
		Orders:   orders,
		Statuses: models.OrderStatuses,
		Username: username,
	})
}

// Ažurira status narudžbe u bazi podataka, zatim šalje SSE notifikaciju svim korisnicima koji trenutno prate tu narudžbu.
func (h *Handler) HandleOrderPut(c *gin.Context) {
	orderID := c.Param("id")
	newStatus := c.PostForm("status")

	if err := h.orders.UpdateOrderStatus(orderID, newStatus); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	h.notificationManager.Notify("order:"+orderID, "order_updated")
	c.Redirect(http.StatusSeeOther, "/admin")
}

// Briše narudžbu i njezine stavke, zatim preusmjerava nazad na dashboard.
func (h *Handler) HandleOrderDelete(c *gin.Context) {
	orderID := c.Param("id")

	if err := h.orders.DeleteOrder(orderID); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}
