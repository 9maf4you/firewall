#Login and get token 
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"

#Wrong token
GET http://127.0.0.1:8080/api/v1/rule/1
Authorization: Bearer wrongtokenhere
HTTP 401

POST http://127.0.0.1:8080/api/v1/rule/1
Authorization: Bearer wrongtokenhere
HTTP 401

DELETE http://127.0.0.1:8080/api/v1/rule/1
Authorization: Bearer wrongtokenhere
HTTP 401

#token is not specified
GET http://127.0.0.1:8080/api/v1/rule/1
HTTP 401

POST http://127.0.0.1:8080/api/v1/rule/1
HTTP 401

DELETE http://127.0.0.1:8080/api/v1/rule/1
HTTP 401

#Allowed user
GET http://127.0.0.1:8080/api/v1/rule/1
Authorization: Bearer {{ token }}
HTTP 200

POST http://127.0.0.1:8080/api/v1/rule/
Authorization: Bearer {{ token }}
HTTP 422

DELETE http://127.0.0.1:8080/api/v1/rule/1000
Authorization: Bearer {{ token }}
HTTP 404