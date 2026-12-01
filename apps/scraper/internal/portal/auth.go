package portal

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type LoginForm struct {
	Action string
	Method string
	Fields url.Values
}

type LoginPage struct {
	BodyBytes []byte
	URL       *url.URL
}

func FetchLoginPage(client *Client) (*LoginPage, error) {

	res, err := client.Client.Get(client.BaseURL)
	if err != nil {
		fmt.Println("Error in Network Response")
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Println("Error in the HTTP Response")
		return nil, fmt.Errorf("err in the FetchLoginPage() %d", res.StatusCode)
	}

	fmt.Println(res.StatusCode)
	fmt.Println(res.Location())
	fmt.Println(res.Request.URL)
	fmt.Println(res.Request.URL.Host)
	fmt.Println(res.Request.URL.Path)
	fmt.Println(res.Header.Get("Content-Type"))
	fmt.Println(res.Header.Get("Content-Length"))
	fmt.Println(res.Header.Get("Server"))

	fmt.Println("Cookies From the Response")
	fmt.Printf("Count of the Response Cookie is %d", len(res.Cookies()))
	for _, val := range res.Cookies() {
		fmt.Println(val.Name)
		fmt.Println(val.Value)
	}

	fmt.Println("Cookies From the Client")
	fmt.Printf("Count of the Client Cookie is %d", len(res.Cookies()))
	for _, val := range client.Client.Jar.Cookies(res.Request.URL) {
		fmt.Println(val.Name)
		fmt.Println(val.Value)
	}

	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error in Reading the bytes")
		return nil, err
	}
	return &LoginPage{
		BodyBytes: bodyBytes,
		URL:       res.Request.URL,
	}, nil
}

func ParseLoginPage(loginPageDetails *LoginPage) (*LoginForm, error) {
	loginReader := bytes.NewReader(loginPageDetails.BodyBytes)
	queryDocument, err := goquery.NewDocumentFromReader(loginReader)
	if err != nil {
		return nil, fmt.Errorf("failed to parse login page: %w", err)
	}

	forms := queryDocument.Find("form")

	loginForm := forms.FilterFunction(func(i int, s *goquery.Selection) bool {
		return s.Find(`input[name="username"]`).Length() > 0
	})

	if loginForm.Length() == 0 {
		return nil, fmt.Errorf("No Login Form")
	} else if loginForm.Length() > 1 {
		return nil, fmt.Errorf("More than one logim Form")
	}

	action, present := loginForm.Attr("action")
	if !present {
		return nil, fmt.Errorf("Action not present in the Login Form")
	}

	method, present := loginForm.Attr("method")
	if !present {
		return nil, fmt.Errorf("Method not present in the Login Form")
	}

	if !strings.EqualFold(method, http.MethodPost) {
		return nil, fmt.Errorf("Method is not POST")
	}

	fields := make(url.Values)

	hiddenInputs := loginForm.Find(`input[type="hidden"]`)

	hiddenInputs.Each(func(i int, s *goquery.Selection) {
		name, present := s.Attr("name")
		if !present || name == "" {
			return
		}

		_, disabled := s.Attr("disabled")
		if disabled == true {
			return
		}
		value, _ := s.Attr("value")

		fields.Add(name, value)
	})

	parsedUrl, err := loginPageDetails.URL.Parse(action)
	if err != nil {
		return nil, fmt.Errorf("Failed Parsing the URL %w", err)
	}

	actionString := parsedUrl.String()
	actionString = strings.Trim(actionString, " ")

	return &LoginForm{
		Action: actionString,
		Method: method,
		Fields: fields,
	}, nil
}

type Dashboard struct {
	DashboardBytes []byte
	URL            *url.URL
}

func Login(client *Client, form *LoginForm, usn string, dob string) (*Dashboard, error) {
	form.Fields.Set("username", usn)
	form.Fields.Set("dob", dob)

	// form.Fields.Set("dd", "01")
	// form.Fields.Set("mm", "07")
	// form.Fields.Set("yyyy", "2005")

	res, err := client.Client.PostForm(form.Action, form.Fields)
	if err != nil {
		return nil, fmt.Errorf("error in the Login %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Error in the HTTPS Response in the Login")
	}

	dashboardBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed in Reading the Login Resposne %w", err)
	}

	return &Dashboard{
		DashboardBytes: dashboardBytes,
		URL:            res.Request.URL,
	}, nil
}
