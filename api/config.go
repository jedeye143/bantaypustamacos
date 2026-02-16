package api

// AppConfig defines the centralized configuration for the API and Web URLs.
// This matches the C# AppConfig.cs in the Windows version.
const (
	// ApiBaseUrl is the primary API endpoint
	ApiBaseUrl = "https://nts-rgph-api-g3d9h3f4fkg9d8e8.southeastasia-01.azurewebsites.net"

	// WebAppBaseUrl is the primary web application URL
	WebAppBaseUrl = "https://rgph-web-awc6ebcybpanehfz.southeastasia-01.azurewebsites.net"
)

// Endpoints maps the specific paths used by the service
var Endpoints = struct {
	BlockedSitesForExtension string
	UnifiedLogsLogEvent      string
	AuthLogin                string
}{
	BlockedSitesForExtension: ApiBaseUrl + "/api/BlockedSites/ForExtension",
	UnifiedLogsLogEvent:      ApiBaseUrl + "/api/UnifiedLogs/LogEvent",
	AuthLogin:                ApiBaseUrl + "/api/Auth/Login",
}

// WebAppUrls maps the specific web pages for redirection or help
var WebAppUrls = struct {
	Login    string
	Register string
	Contact  string
	Home     string
}{
	Login:    WebAppBaseUrl + "/Account/Login",
	Register: WebAppBaseUrl + "/Account/Register",
	Contact:  WebAppBaseUrl + "/contact",
	Home:     WebAppBaseUrl,
}
