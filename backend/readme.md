## generate api
goctl api go --api backend.api -dir .

## generate model
gentool -c gen.tool.yml

## build for linux os
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o app backend.go

## account
默认账号：admin@admin.com
默认密码：Admin@123