package main

type PrefixHandler struct {
	// \033[<CODE>m
	// \033[0m clear

	clear string
	blue string
	red string
	yellow string
	green string
}

func NewPrefixHandler() *PrefixHandler {
	return &PrefixHandler{
		clear: "\033[0m",
		blue: "\033[34;94m",
		red: "\033[31;91m",
		green: "\033[32;92m",
		yellow: "\033[33;93m",
	}
}

func (p *PrefixHandler) Info(message string) string {
	return p.blue + "[INFO] " + p.clear + message
}

func (p *PrefixHandler) Error(message string) string {
	return p.red + "[ERROR] " + p.clear + message
}

func (p *PrefixHandler) Proxy(message string) string {
	return p.green + "[PROXY] " + p.clear + message
}

func (p *PrefixHandler) ProxyError(message string) string {
	return p.green + "[PROXY_ERROR] " + p.clear + message
}

func (p *PrefixHandler) Admin(message string) string {
	return p.yellow + "[ADMIN] " + p.clear + message
}

func (p *PrefixHandler) AdminError(message string) string {
	return p.yellow + "[ADMIN_ERROR] " + p.clear + message
}