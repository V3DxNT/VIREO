package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/V3DxNT/VIREO/apps/scraper/internal/portal"
)

var scrapToken string = "Test"

type ScrapeRequest struct {
	USN   string `json:"usn"`
	DOB   string `json:"dob"`
	Token string `json:"token"`
}

func ScraperHandler(w http.ResponseWriter, r *http.Request) {
	var req ScrapeRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Unable to Decode the Request"))
		return
	}

	if req.Token != scrapToken {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("UnAuthorised Request"))
		return
	}

	if req.USN == "" || req.DOB == "" {
		http.Error(w, "USN and DOB required", http.StatusBadRequest)
		return
	}

	client, err := portal.NewClient()
	if err != nil {
		fmt.Println("NewClient error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Unable to Create Client"))
		return
	}

	login_page, err := portal.FetchLoginPage(client)
	if err != nil {
		fmt.Println("FetchLoginPage error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Unable to Fetch Login Page"))
		return
	}

	login_form, err := portal.ParseLoginPage(login_page)
	if err != nil {
		fmt.Println("ParseLoginPage error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Unable to Parse Login Page"))
		return
	}

	dashboard_response, err := portal.Login(client, login_form, req.USN, req.DOB)
	if err != nil {
		fmt.Println("Login error:", err)
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Unable to Login"))
		return
	}

	dashboardData, err := portal.ParseDashboardPage(dashboard_response)
	if err != nil {
		fmt.Println("ParseDashboardPage error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Unable to Parse Dashboard data"))
		return
	}

	responseBytes, err := json.Marshal(dashboardData)
	if err != nil {
		fmt.Println("Marshal error:", err)
		http.Error(w, "Unable to serialize dashboard data",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseBytes)

}
