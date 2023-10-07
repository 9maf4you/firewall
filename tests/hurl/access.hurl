#Wrong user
GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: not-allowed-user
HTTP 403

POST http://127.0.0.1:8080/api/v1/rule/1
User-Agent: not-allowed-user
HTTP 403

DELETE http://127.0.0.1:8080/api/v1/rule/1
User-Agent: not-allowed-user
HTTP 403

#User is not specified
GET http://127.0.0.1:8080/api/v1/rule/1
HTTP 403

POST http://127.0.0.1:8080/api/v1/rule/1
HTTP 403

DELETE http://127.0.0.1:8080/api/v1/rule/1
HTTP 403

#Allowed user
GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: user1
HTTP 200

POST http://127.0.0.1:8080/api/v1/rule/
User-Agent: user1
HTTP 422

DELETE http://127.0.0.1:8080/api/v1/rule/1000
User-Agent: user1
HTTP 404