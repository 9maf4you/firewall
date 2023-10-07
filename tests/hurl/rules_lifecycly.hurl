
POST http://127.0.0.1:8080/api/v1/rule/
Content-Type: application/json
User-Agent: user1
{
  "target": "ACCEPT",
  "prot": "tcp",
  "opt": 0,
  "source": [
  {
    "type": 2,
    "ds": 2,
    "name": "src1"
  },{
    "type": 2,
    "ds": 2,
    "name": "src2"
  }
],
  "destination": [{
    "type": 1,
    "ds": 1,
    "name": "dst1"
  }
],
  "goto": false,
  "matchers": null
}
HTTP 200


GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: user1
HTTP 200
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.target" == "ACCEPT"
jsonpath "$.prot" == "tcp"
jsonpath "$.opt" == 0
jsonpath "$.source[0].ID" == 1
jsonpath "$.source[0].ds" == 2
jsonpath "$.source[0].type" == 2
jsonpath "$.source[0].name" == "src1"
jsonpath "$.source[0].ID" == 1
jsonpath "$.destination[0].ds" == 1
jsonpath "$.destination[0].type" == 1
jsonpath "$.destination[0].name" == "dst1"
jsonpath "$.goto" == false
jsonpath "$.matchers" == null


DELETE http://127.0.0.1:8080/api/v1/rule/1
Content-Type: application/json
User-Agent: user1
HTTP 200

GET http://127.0.0.1:8080/api/v1/rule/1
User-Agent: user1
HTTP 404