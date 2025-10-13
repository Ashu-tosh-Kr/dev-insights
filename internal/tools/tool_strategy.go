package tools

type ToolStrategy interface {
	Fetch() (map[string]any, string, error)
}
