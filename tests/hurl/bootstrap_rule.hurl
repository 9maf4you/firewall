#Login and get token 
POST http://127.0.0.1:8080/login
[FormParams]
user: user1
password: password

HTTP 200
[Captures]
token: jsonpath "$['token']"

#Testing rules
POST http://127.0.0.1:8080/api/v1/rule/
Authorization: Bearer {{ token }}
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