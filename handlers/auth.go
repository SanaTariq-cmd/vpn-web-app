package handlers

import (
    "bytes"
    "encoding/json"
    "html/template"
    "net/http"
    "os"

    "vpn-web-app/middleware"
)

type LoginPageData struct {
    Error string
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Success bool   `json:"success"`
    Token   string `json:"token"`
    Error   string `json:"error"`
}

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles(
        "templates/layout.html",
        "templates/login.html",
    ))
    
    data := LoginPageData{
        Error: r.URL.Query().Get("error"),
    }
    
    tmpl.ExecuteTemplate(w, "layout", data)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
    r.ParseForm()
    email := r.FormValue("email")
    password := r.FormValue("password")
    
    loginReq := LoginRequest{
        Email:    email,
        Password: password,
    }
    
    jsonData, _ := json.Marshal(loginReq)
    
    apiURL := os.Getenv("API_BASE_URL") + "/api/v1/auth/login"
    resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        http.Redirect(w, r, "/login?error=Connection+error", http.StatusSeeOther)
        return
    }
    defer resp.Body.Close()
    
    var loginResp LoginResponse
    json.NewDecoder(resp.Body).Decode(&loginResp)
    
    if !loginResp.Success || loginResp.Token == "" {
        http.Redirect(w, r, "/login?error=Invalid+email+or+password", http.StatusSeeOther)
        return
    }
    
    session, _ := middleware.Store.Get(r, "vpn-session")
    session.Values["authenticated"] = true
    session.Values["token"] = loginResp.Token
    session.Values["email"] = email
    session.Save(r, w)
    
    http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
    session, _ := middleware.Store.Get(r, "vpn-session")
    email := session.Values["email"]
    
    tmpl := template.Must(template.ParseFiles(
        "templates/layout.html",
        "templates/dashboard.html",
    ))
    
    data := map[string]interface{}{
        "Email": email,
    }
    
    tmpl.ExecuteTemplate(w, "layout", data)
}
