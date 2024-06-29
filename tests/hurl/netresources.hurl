#Login and get token
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"


POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "192.168.10.11" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "192.168.10.11/24" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "555.55.55.555" }
HTTP 422

POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "555.55.55.555/8" }
HTTP 422

POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "0/0" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "0.0.0.0" }
HTTP 200


#Check for duplicates
POST http://127.0.0.1:8080/api/v1/netresources/
Authorization: Bearer {{ token }}
{ "name" : "192.168.10.11" }
HTTP 422



