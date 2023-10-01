GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: not-allowed-user
HTTP 403

GET http://127.0.0.1:8080/api/v1/rule/1
HTTP 403

GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: user1
HTTP 200


