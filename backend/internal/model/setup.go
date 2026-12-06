package model

type StoreInput struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	OpenHours string `json:"open_hours"`
}

type AdminInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type SetupInput struct {
	Token string     `json:"setup_token"`
	Store StoreInput `json:"store"`
	Admin AdminInput `json:"admin"`
}

type SetupParams struct {
	StoreName         string
	StoreAddress      string
	StorePhone        string
	StoreOpenHours    string
	AdminName         string
	AdminEmail        string
	AdminPhone        string
	AdminPasswordHash string
}
