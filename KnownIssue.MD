# Known issue

#Data Base
## Gorm not support array type
```go
Port []int32 `gorm:"type:integer[]" json:"port"`
```

Gorm generates this query
```sql
INSERT INTO "rules" ("created_at","updated_at","deleted_at","target","prot","port","comment") VALUES ('2023-12-16 23:42:13.496','2023-12-16 23:42:13.496',NULL,'ACCEPT','tcp',(80,443),'a new 10') RETURNING "id" 
```
for 
```go
databases.PGDB.Debug().Create(&rule)
```
it returns this error
`ERROR: column "port" is of type integer[] but expression is of type record (SQLSTATE 42804)`

The problem is that

So the query has to be 
```sql
INSERT INTO "rules" ("target","prot","port") VALUES ('ACCEPT','tcp', ARRAY[80,80])
```
or 
```sql
INSERT INTO "rules" ("target","prot","port") VALUES ('ACCEPT','tcp', '{80,80}')
```
