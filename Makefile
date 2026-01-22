default:
	go build -ldflags="-s -w" -o email-dump dump/*.go

win:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o email-dump.exe dump/*.go