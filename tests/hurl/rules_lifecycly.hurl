
POST http://127.0.0.1:8080/api/v1/rule/
Content-Type: application/json
{
  "target": "ACCEPT",
  "prot": "tcp",
  "opt": 0,
  "source": [{
    "type": 2,
    "ds": 2,
    "name": "hurlsrc1"
  },{
    "type": 2,
    "ds": 2,
    "name": "hurlsrc2"
  }
],
  "destination": [{
    "type": 1,
    "ds": 1,
    "name": "dst3"
  }
],
  "goto": false,
  "matchers": null
}
HTTP 200

GET http://127.0.0.1:8080/api/v1/table/hurltestdst
HTTP 200
[Asserts]
header "Content-Type" contains "application/json"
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
jsonpath "$.destination[0].name" == "hurltestdst"
jsonpath "$.goto" == false
jsonpath "$.matchers" == null

