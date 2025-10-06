package datasources

// DataSource represents a supported integration tool
type DataSource struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Category    string                 `json:"category"`
	Description string                 `json:"description"`
	AuthType    string                 `json:"auth_type"`
	Config      map[string]interface{} `json:"config"`
	Enabled     bool                   `json:"enabled"`
}

// GetAll returns all available data sources
func GetAll() []DataSource {
	return []DataSource{
		{
			ID:          "GITHUB",
			Name:        "GitHub",
			Category:    "SCM",
			Description: "Source Code Management - Connect to GitHub repositories",
			AuthType:    "token",
			Config: map[string]interface{}{
				"required_fields": []string{"token", "organization"},
				"optional_fields": []string{"base_url"},
				"scopes":          []string{"repo", "read:org", "read:user"},
				"token_help":      "Generate a Personal Access Token from GitHub Settings > Developer settings > Personal access tokens",
				"docs_url":        "https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/creating-a-personal-access-token",
			},
			Enabled: true,
		},
		// Future data sources can be added here
		// {
		//     ID:          "JIRA",
		//     Name:        "Jira",
		//     Category:    "Issue Tracker",
		//     Description: "Issue and Project Tracking - Connect to Jira projects",
		//     AuthType:    "token",
		//     Config: map[string]interface{}{
		//         "required_fields": []string{"token", "domain", "email"},
		//         "optional_fields": []string{"project_key"},
		//         "token_help":      "Generate an API token from Jira Account Settings",
		//     },
		//     Enabled: false,
		// },
	}
}

// GetByCategory returns data sources filtered by category
func GetByCategory(category string) []DataSource {
	var filtered []DataSource
	for _, ds := range GetAll() {
		if ds.Category == category {
			filtered = append(filtered, ds)
		}
	}
	return filtered
}

// GetByID returns a specific data source by ID
func GetByID(id string) (*DataSource, bool) {
	for _, ds := range GetAll() {
		if ds.ID == id {
			return &ds, true
		}
	}
	return nil, false
}

// GetCategories returns all available categories with their data sources
func GetCategories() map[string][]string {
	categories := make(map[string][]string)
	for _, ds := range GetAll() {
		categories[ds.Category] = append(categories[ds.Category], ds.ID)
	}
	return categories
}
