package portal

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"time"
)

type Client struct {
	Client  *http.Client
	BaseURL string
}

const BaseURL = "https://nmitparents.contineo.in"

func NewClient() (*Client, error) {

	jar, err := cookiejar.New(nil)
	if err != nil {
		fmt.Println("Error in the Cookie Jar ")
		fmt.Println(err)
		return nil, err
	}
	client := &Client{
		&http.Client{
			Timeout: 50 * time.Second,
			Jar:     jar,
			// CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// 	return http.ErrUseLastResponse
			// },
		},
		BaseURL,
	}
	return client, nil
}
