#Login and get token 
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"


GET http://127.0.0.1:8080/api/v1/rule/1
Authorization: Bearer {{ token }}
HTTP 404