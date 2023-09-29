#Add policy
GET http://127.0.0.1:8080/api/v1/table/555.555.555.555
HTTP 404

GET http://127.0.0.1:8080/api/v1/rule/1
HTTP 200

GET http://127.0.0.1:8080/api/v1/rule/555.555.555.555
HTTP 404

GET http://127.0.0.1:8080/api/v1/rule/10000000000000000000000
HTTP 404


GET http://127.0.0.1:8080/api/v1/rule/1
HTTP 200
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.ID" == 1
jsonpath "$.target" == "DROP"
jsonpath "$.prot" == "tcp"
jsonpath "$.opt" == 0
jsonpath "$.source[0].ID" == 1
jsonpath "$.source[0].ds" == 1
jsonpath "$.source[0].type" == 1
jsonpath "$.source[0].name" == "src1"
jsonpath "$.source[0].ID" == 1
jsonpath "$.destination[0].ds" == 1
jsonpath "$.destination[0].type" == 1
jsonpath "$.destination[0].name" == "dst1"
jsonpath "$.goto" == false
jsonpath "$.matchers" == null


