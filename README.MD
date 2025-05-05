## nacos

docker run -d --name nacos -p 8848:8848 -p9848:9848 -e MODE=standalone nacos/nacos-server

- mac
```bash
docker run -d --name nacos --platform=linux/amd64  -p 8848:8848 -p9848:9848 -e MODE=standalone -e NACOS_AUTH_ENABLE=false  nacos/nacos-server:v2.3.2
```