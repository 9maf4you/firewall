#Login and get token 
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"


### Table for agent ###
GET http://127.0.0.1:8080/api/v1/table/555.555.555.555
Authorization: Bearer {{ token }}
HTTP 404


### List of rule by id ###
# ID is wrong should be 400
GET http://127.0.0.1:8080/api/v1/rule/555.555.555.555
Authorization: Bearer {{ token }}
HTTP 400

GET http://127.0.0.1:8080/api/v1/rule/1000000000000
Authorization: Bearer {{ token }}
HTTP 404
