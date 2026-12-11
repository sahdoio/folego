# Quickstart: English and Brazilian Portuguese

With `make dev` running:

```bash
API=http://localhost:3000/api
J='Content-Type: application/json'

# Same failure, two locales — same code, translated detail
curl -s -H "$J" -d '{"email":"nobody@email.com","password":"wrong123"}' $API/session
curl -s -H "$J" -H 'Accept-Language: pt-BR' -d '{"email":"nobody@email.com","password":"wrong123"}' $API/session

# Weighted header picks pt-BR; headers are set
curl -si -H 'Accept-Language: fr;q=0.9, pt;q=0.8' $API/nothing | grep -iE 'content-language|vary|^\{'

# Web app redirects by browser language
curl -si -H 'Accept-Language: pt-BR' http://localhost:3000/ | grep -i location   # /pt-BR
curl -si -H 'Accept-Language: de' http://localhost:3000/ | grep -i location      # /en
curl -s -L -o /dev/null -w '%{http_code} %{url_effective}\n' http://localhost:3000/fr   # 404 at /en/fr
```
