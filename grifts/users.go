package grifts

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/gobuffalo/grift/grift"
	"golang.org/x/term"

	"go_buffalo_guestbook/models"
)

var _ = grift.Namespace("users", func() {
	grift.Desc("create", "Creates a new user")
	grift.Add("create", func(c *grift.Context) error {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Email: ")
		email, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		email = strings.TrimSpace(email)

		fmt.Print("Password: ")
		password, err := readPassword(reader)
		if err != nil {
			return err
		}
		if term.IsTerminal(int(os.Stdin.Fd())) {
			fmt.Println()
		}

		fmt.Print("Password confirmation: ")
		passwordConfirmation, err := readPassword(reader)
		if err != nil {
			return err
		}
		if term.IsTerminal(int(os.Stdin.Fd())) {
			fmt.Println()
		}

		if email == "" || password == "" || passwordConfirmation == "" {
			fmt.Println("Email, password, and password confirmation are required.")
			return nil
		}

		u := &models.User{
			Email:                email,
			Password:             password,
			PasswordConfirmation: passwordConfirmation,
		}

		verrs, err := u.Create(models.DB)
		if err != nil {
			return err
		}

		if verrs.HasAny() {
			fmt.Println(verrs)
			return nil
		}

		fmt.Printf("User created: %s\n", u.Email)
		return nil
	})
})

func readPassword(reader *bufio.Reader) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(passwordBytes)), nil
	}

	password, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(password), nil
}
