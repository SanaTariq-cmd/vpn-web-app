package main

import (
    "html/template"
     "bytes"
     "io"
    "encoding/json"
    "log"
    "net/http"
    "os"

    "github.com/gorilla/mux"
    "github.com/gorilla/sessions"
    "github.com/joho/godotenv"
)

var (
    store *sessions.CookieStore
    apiBaseURL string
    templates *template.Template
)

func init() {
    godotenv.Load()
    
    secret := os.Getenv("SESSION_SECRET")
    if secret == "" {
        secret = "default-secret-key-change-in-production"
    }
    store = sessions.NewCookieStore([]byte(secret))
    
    apiBaseURL = os.Getenv("API_BASE_URL")
    if apiBaseURL == "" {
        apiBaseURL = "https://vpn-backend-code-production.up.railway.app"
    }
    
    // Parse all templates
    templates = template.Must(template.ParseGlob("templates/*.html"))
}
func serversHandler(w http.ResponseWriter, r *http.Request) {
    // Get token from session
    session, _ := store.Get(r, "vpn-session")
    token, ok := session.Values["token"].(string)
    if !ok {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    // Call Railway API to get real servers
    apiURL := "https://vpn-backend-code-production.up.railway.app/api/v1/vpn/servers"
    req, _ := http.NewRequest("GET", apiURL, nil)
    req.Header.Set("Authorization", "Bearer "+token)

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        data := struct{ Error string }{ Error: "Failed to connect to server" }
        templates.ExecuteTemplate(w, "error.html", data)
        return
    }
    defer resp.Body.Close()

    // Read the response body
    body, _ := io.ReadAll(resp.Body)
    
    // Parse the API response structure
    var apiResponse struct {
        Success bool                   `json:"success"`
        Count   int                    `json:"count"`
        Servers []map[string]interface{} `json:"servers"`
    }
    
    if err := json.Unmarshal(body, &apiResponse); err != nil {
        data := struct{ Error string }{ Error: "Invalid server response" }
        templates.ExecuteTemplate(w, "error.html", data)
        return
    }

    // Check if API call was successful
    if !apiResponse.Success {
        data := struct{ Error string }{ Error: "API returned error" }
        templates.ExecuteTemplate(w, "error.html", data)
        return
    }

    // Render template with servers
    data := struct {
        Servers []map[string]interface{}
    }{
        Servers: apiResponse.Servers,
    }

    templates.ExecuteTemplate(w, "servers.html", data)
}


func main() {
    r := mux.NewRouter()
    
    // Serve static files
    r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
    
    // Routes
    r.HandleFunc("/", homeHandler)
    r.HandleFunc("/login", loginPageHandler).Methods("GET")
    r.HandleFunc("/login", loginHandler).Methods("POST")
    r.HandleFunc("/servers", serversHandler).Methods("GET") 
    r.HandleFunc("/dashboard", dashboardHandler).Methods("GET")
    r.HandleFunc("/logout", logoutHandler).Methods("GET")
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("🚀 Server starting on http://localhost:%s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func loginPageHandler(w http.ResponseWriter, r *http.Request) {
    data := struct {
        Error string
    }{
        Error: r.URL.Query().Get("error"),
    }
    templates.ExecuteTemplate(w, "login.html", data)
}
func loginHandler(w http.ResponseWriter, r *http.Request) {
    email := r.FormValue("email")
    password := r.FormValue("password")
    
    // Prepare API request
    apiURL := "https://vpn-backend-code-production.up.railway.app/api/v1/auth/login"
    
    jsonData := []byte(`{"email":"` + email + `","password":"` + password + `"}`)
    
    // Call Railway API
    resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        http.Redirect(w, r, "/login?error=Connection+error", http.StatusSeeOther)
        return
    }
    defer resp.Body.Close()
    
    // Parse response
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    
    // Check if login successful
    if success, ok := result["success"].(bool); ok && success {
        // Store token and email in session
        session, _ := store.Get(r, "vpn-session")
        session.Values["authenticated"] = true
        session.Values["email"] = email
        if token, ok := result["token"].(string); ok {
            session.Values["token"] = token
        }
        session.Save(r, w)
        
        http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
    } else {
        // Login failed
        errorMsg := "Invalid email or password"
        if msg, ok := result["error"].(string); ok {
            errorMsg = msg
        }
        http.Redirect(w, r, "/login?error="+errorMsg, http.StatusSeeOther)
    }
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
    session, _ := store.Get(r, "vpn-session")
    email := session.Values["email"]
    
    data := struct {
        Email interface{}
    }{
        Email: email,
    }
    templates.ExecuteTemplate(w, "dashboard.html", data)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
    session, _ := store.Get(r, "vpn-session")
    session.Values["authenticated"] = false
    session.Values["token"] = ""
    session.Save(r, w)
    http.Redirect(w, r, "/login", http.StatusSeeOther)
}
