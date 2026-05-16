go build -o urlparser
for linux 
GOOS=linux GOARCH=amd64 go build -o urlparser
for windows GOOS=windows GOARCH=amd64 go build -o urlparser.exe
for mac 
GOOS=darwin GOARCH=amd64 go build -o urlparser
for linux to make the command available globally 
sudo mv urlparser /usr/local/bin/
urlparser "https://google.com?q=test"