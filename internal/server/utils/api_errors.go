package util

type Error404 struct {
	Message string `json:"message"`
}

func (e Error404) Error() string {
	return e.Message
}

type Error400 struct {
	Message string `json:"message"`
}

func (e Error400) Error() string {
	return e.Message
}

type Error403 struct {
	Message string `json:"message"`
}

func (e Error403) Error() string {
	return e.Message
}

type Error429 struct {
	Message string `json:"message"`
}

func (e Error429) Error() string {
	return e.Message
}

type Error401 struct {
	Message string `json:"message"`
}

func (e Error401) Error() string {
	return e.Message
}

type Error500 struct {
	Message string
}

func (e Error500) Error() string {
	return e.Message
}
