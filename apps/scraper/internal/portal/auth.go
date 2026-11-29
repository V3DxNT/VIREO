package portal

import (
	"fmt"
	"io"
	"net/http"
)

func FetchLoginPage(client *Client) ([]byte, error) {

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
	return bodyBytes, nil
}
