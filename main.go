package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"gopkg.in/telebot.v4"
)

type GitHubUser struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	PublicRepos int    `json:"public_repos"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
}

type GitHubRepo struct {
	Name        string `json:"name"`
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	Language    string `json:"language"`
	Owner       struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type CommitResponse struct {
	Sha    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name string    `json:"name"`
			Date time.Time `json:"date"`
		} `json:"author"`
	} `json:"commit"`
	HtmlURL string `json:"html_url"`
}

func Search_user(user string) (*GitHubUser, error) {
	request := fmt.Sprintf("https://api.github.com/users/%s", user)
	resp, err := http.Get(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var reponse GitHubUser
	err = json.NewDecoder(resp.Body).Decode(&reponse)
	if err != nil {
		return nil, err
	}
	return &reponse, nil
}

func Search_repo(owner, repo string) (*GitHubRepo, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var repository GitHubRepo
	if err := json.NewDecoder(resp.Body).Decode(&repository); err != nil {
		return nil, err
	}
	return &repository, nil
}

func Search_commits(owner, repo string, limit int) ([]CommitResponse, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits", owner, repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var commits []CommitResponse
	if err := json.NewDecoder(resp.Body).Decode(&commits); err != nil {
		return nil, err
	}
	if len(commits) > limit {
		commits = commits[:limit]
	}
	return commits, nil
}

func exchangeCodeForToken(code string) (string, error) {
	data := url.Values{}
	data.Set("client_id", "Ov23li1ew2t8eu6zSGz2")
	data.Set("client_secret", "741a7d237454b5e0d989b68a01b57f521107cd82")
	data.Set("code", code)

	resp, err := http.PostForm("https://github.com/login/oauth/access_token", data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var tokenResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}
	return tokenResp["access_token"].(string), nil
}

func getUserInfo(token string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "token "+token)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var user map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return user, nil
}

func main() {
	pref := telebot.Settings{
		Token:  "7661575161:AAHzh4JR5lUEIclXVd5mDD65bGHKApqPwFM",
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}
	bot, err := telebot.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	bot.Handle("/start", func(ctx telebot.Context) error {
		return ctx.Send("Привет напиши /user или /repo или /login")
	})

	bot.Handle("/user", func(ctx telebot.Context) error {
		args := ctx.Args()
		if len(args) < 1 {
			return ctx.Send("Сначала напиши /user потом через пробел юзернейм пользователя")
		}
		username := args[0]
		user, err := Search_user(username)
		if err != nil {
			return ctx.Send("Ошибка при запросе к GitHub")
		}
		msg := fmt.Sprintf(
			"Пользователь: %s\nИмя: %s\nРепозиториев: %d\nПодписчиков: %d\nПодписок: %d",
			user.Login, user.Name, user.PublicRepos, user.Followers, user.Following,
		)
		return ctx.Send(msg)
	})

	bot.Handle("/repo", func(ctx telebot.Context) error {
		args := ctx.Args()
		if len(args) < 2 {
			return ctx.Send("Сначала напиши /repo потом через пробелы имя пользователя и репо")
		}
		owner := args[0]
		repo := args[1]
		repository, err := Search_repo(owner, repo)
		if err != nil {
			return ctx.Send("Ошибка при запросе к GitHub")
		}
		msg := fmt.Sprintf(
			"Репозиторий: %s\n Владелец: %s\n Stars: %d\n Forks: %d\n Язык: %s\n Описание: %s",
			repository.FullName, repository.Owner.Login, repository.Stars, repository.Forks, repository.Language, repository.Description,
		)
		return ctx.Send(msg)
	})

	bot.Handle("/activity", func(c telebot.Context) error {
		args := c.Args()
		if len(args) < 2 {
			return c.Send("Напиши снчала /activity а затем через пробел имя пользователя и его репо")
		}
		owner, repo := args[0], args[1]
		commits, err := Search_commits(owner, repo, 5)
		if err != nil {
			return c.Send("Ошибка при получении активности")
		}
		msg := "Последние 5 коммитов:\n\n"
		for _, commit := range commits {
			msg += fmt.Sprintf("• %s — %s (%s)\n",
				commit.Commit.Author.Name,
				commit.Commit.Message,
				commit.Commit.Author.Date.Format("2006-01-02"))
		}
		return c.Send(msg)
	})

	bot.Handle("/login", func(c telebot.Context) error {
		loginURL := fmt.Sprintf("https://github.com/login/oauth/authorize?client_id=%s&scope=read:user&redirect_uri=http://localhost:8080/callback", "Ov23lig7GEnXs59thkQh")
		btn := telebot.InlineButton{Text: "Авторизоваться через GitHub", URL: loginURL}
		return c.Send("Нажми кнопку для входа:", &telebot.ReplyMarkup{InlineKeyboard: [][]telebot.InlineButton{{btn}}})
	})

	go func() {
		http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
			code := r.URL.Query().Get("code")
			token, err := exchangeCodeForToken(code)
			if err != nil {
				http.Error(w, "Ошибка токена", http.StatusInternalServerError)
				return
			}
			user, err := getUserInfo(token)
			if err != nil {
				http.Error(w, "Ошибка пользователя", http.StatusInternalServerError)
				return
			}
			fmt.Fprintf(w, "Привет, %s!", user["login"])
		})
		http.ListenAndServe(":8080", nil)
	}()

	bot.Start()
}
