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

	grift.Desc("list", "Lists all users")
	grift.Add("list", func(c *grift.Context) error {
		users := models.Users{}
		if err := models.DB.All(&users); err != nil {
			return err
		}

		fmt.Printf("Users: %d\n\n", len(users))
		if len(users) == 0 {
			fmt.Println("No users found.")
			return nil
		}

		headers := []string{"#", "ID", "EMAIL", "CREATED AT", "UPDATED AT"}
		rows := make([][]string, len(users))
		for i, u := range users {
			rows[i] = []string{
				fmt.Sprintf("%d", i+1),
				u.ID.String(),
				u.Email,
				u.CreatedAt.Format("2006-01-02 15:04:05"),
				u.UpdatedAt.Format("2006-01-02 15:04:05"),
			}
		}
		printTable(headers, rows)

		return nil
	})

	grift.Desc("delete_all", "Deletes all users")
	grift.Add("delete_all", func(c *grift.Context) error {
		count, err := models.DB.Count(&models.User{})
		if err != nil {
			return err
		}

		if count == 0 {
			fmt.Println("No users to delete.")
			return nil
		}

		fmt.Printf("This will permanently delete all %d user(s).\n", count)
		fmt.Print("Type 'yes' to confirm: ")

		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		if strings.TrimSpace(strings.ToLower(response)) != "yes" {
			fmt.Println("Aborted.")
			return nil
		}

		if err := models.DB.RawQuery("DELETE FROM users").Exec(); err != nil {
			return err
		}

		fmt.Printf("Deleted %d user(s).\n", count)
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
