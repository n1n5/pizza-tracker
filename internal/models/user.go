package models

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

type UserModel struct {
	DB *gorm.DB
}

// Two-step autentifikacija: prvo se pronalazi korisnik po korisničkom imenu, zatim se šifra provjerava u odnosu na bcrypt hash. U oba slučaja vraća se generička greška "neispravni podaci za prijavu" kako se ne bi otkrilo postoji li korisničko ime.
func (u *UserModel) AuthenticateUser(username, password string) (*User, error) {
	var user User

	if err := u.DB.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}

		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("Invalid credentials")
	}

	return &user, nil
}

// Koristi ga auth middleware na svakom zaštićenom zahtjevu kako bi potvrdio da korisnik i dalje postoji u bazi podataka.
func (u *UserModel) GetUserByID(id string) (*User, error) {
	var user User

	if err := u.DB.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
