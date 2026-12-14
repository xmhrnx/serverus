package dialogs

// Ask shows req and waits for the answer. Call it off the UI goroutine.
func (p *SecretPrompt) Ask(req SecretRequest) SecretAnswer {
	p.turn.Lock()
	defer p.turn.Unlock()
	reply := make(chan SecretAnswer, 1)
	p.app.Post(func() {
		p.req, p.reply = req, reply
		p.field.SetText("")
		p.field.Password(req.Hidden)
		p.field.Placeholder(req.Label)
		p.remember.SetChecked(true)
		p.open = true
		p.field.Focus()
	})
	return <-reply
}
