package main

import "pizza-tracker/internal/models"

// Svi HTTP handleri su unutar ove strukture. Inject-aju se jednom pri pokretanju, umjesto da se prosljeđuju kroz funkcije ili vuku iz globalnih varijabli.
type Handler struct {
	orders              *models.OrderModel
	users               *models.UserModel
	notificationManager *NotificationManager
}

// Konstruktor. Prima DBModel, izvlači podmodele i stvara novi NotificationManager.
func NewHandler(dbModel *models.DBModel) *Handler {
	return &Handler{
		orders:              &dbModel.Order,
		users:               &dbModel.User,
		notificationManager: NewNotificationManager(),
	}
}
