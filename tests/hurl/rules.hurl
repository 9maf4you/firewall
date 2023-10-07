### Table for agent ###
GET http://127.0.0.1:8080/api/v1/table/555.555.555.555
User-Agent: user1
HTTP 404


### List of rule by id ###
# ID is wrong should be 400
GET http://127.0.0.1:8080/api/v1/rule/555.555.555.555
User-Agent: user1
HTTP 400

GET http://127.0.0.1:8080/api/v1/rule/1000000000000
User-Agent: user1
HTTP 404
