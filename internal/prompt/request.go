package prompt

const defaultModel = "gemini-2.5-flash"

type Request struct {
	Text  string
	Model string
}

func NewRequest(text, model string) Request {
	if model == "" {
		model = defaultModel
	}

	return Request{
		Text:  text,
		Model: model,
	}
}
