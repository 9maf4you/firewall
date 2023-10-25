#Login and get token 
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"


POST http://127.0.0.1:8080/api/v1/datasource/1/resources/
Authorization: Bearer {{ token }}
{ "name" : "dst1" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/datasource/1/resources/
Authorization: Bearer {{ token }}
{ "name" : "dst2" }
HTTP 200

#Check for duplicates
POST http://127.0.0.1:8080/api/v1/datasource/1/resources/
Authorization: Bearer {{ token }}
{ "name" : "dst1" }
HTTP 400

POST http://127.0.0.1:8080/api/v1/datasource/1/resources/
Authorization: Bearer {{ token }}
{ "name" : "dst2" }
HTTP 400

PATCH http://127.0.0.1:8080/api/v1/datasource/1/groups/resourcegroup1/
Authorization: Bearer {{ token }}
{ "name" : "dst1" }
HTTP 200

