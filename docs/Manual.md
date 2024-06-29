- [Принципы](#принципы)
- [О группах и ресурсах.](#о-группах-и-ресурсах)
  - [Условия для определения чем является сущность группа или ресурс.](#условия-для-определения-чем-является-сущность-группа-или-ресурс)
    - [Ресурс](#ресурс)
    - [Группа](#группа)
- [Интерфейс](#интерфейс)
    - [YafManager Interface](#yafmanager-interface)
    - [YafGroupManager Interface](#yafgroupmanager-interface)
    - [YafNetGroupManager Interface](#yafnetgroupmanager-interface)
    - [YafResourceManager Interface](#yafresourcemanager-interface)
  - [Interface v2](#interface-v2)
    - [YafManager Interface](#yafmanager-interface-1)
    - [ResourceManager Interface](#resourcemanager-interface)
    - [GroupManager Interface](#groupmanager-interface)
    - [NetGroupManager Interface](#netgroupmanager-interface)

# Принципы
Host-Based Firewall как система построена на принципах владения хостом, 
потому что **Host** Based.
В понятие Host также входит и группы хостов в компаниях, где управления построенное на работе с группами хостов, которые выполняют определенные роли.

> Yaf несет с собой эту концепцию и хост **всегда** дожен состоять хотя бы в 
> одной группе. Даже, если такой хост будет единственный в этой группе.

Это значит, что для управления правилом сотрудник дожен являтся владельцем ( иметь привелегии) хоста или группы. Причем не важно какой цепочкой он будет управлять.

# О группах и ресурсах.
## Условия для определения чем является сущность группа или ресурс.
### Ресурс
Ресурс - фундаментальная, низкоуровневая сущность. Значит, что объект может быть разрезелвлен через DNS или сам является IP адресом или сетью.
То есть является тем объектом, с которым может работать фаервол.

| Name     | Contains        | 
|----------|----------       |
| FQDN     | [ ]IPs          |
| IP       | None ( IP )     |
| Network  | None ( [ ]IPs ) |

### Группа 
Группа - объединяет один или более [Ресурс](#Ресурс). Группы могут иметь разные связи с ресурсами.
- Группа объект, который требует низкоуровневого резолвера ( DNS ), чтобы привести его в состояние готовое для употребления фаерволом - FQDN/ NET / IP


> Бывают систуации, когда за пользователем закреплен определенный IP адрес, 
> например для доступа к ресурсу. И таких пользователей может быть несколько. 
> Появляется вполне законное желание объеденить их в группу. 
> НО для этого потребуется отдельный модуль ( и датасерс ), который будет заниматься резолвингом. В концепцию с локальным хранилищем не укладывается специфичные группы, например UserGroup.

- Tags - так же как и группа является контейнером. Но в отличие от группы могут иметь связь много ко многим.


| Name       | Contains             | 
|----------  |----------            |
| Group      | [ ]Resource          |
| Tags       | [ ]Resource          |
| NetGroups  | [ ]Netowrks / [ ]IPs |

# Интерфейс
```go
type struct NetGroup {
  //Mehtod | returns
}

NetContained()    error
NetContains()     []NetResource // does gorm support INET type
Contained()       error
Contains()        error
TagContained()    error
TagContains()     error
```

```go
type struct NetResource {
  //Mehtod | returns
}
NetContained()    []NetGroup // Allways returns a single NetGroup
NetContains()     error 
Contained()       error
Contains()        error
TagContained()    error
TagContains()     error
```

```go
type struct Group {
  //Mehtod | returns
}
NetContained()    error
NetContains()     error 
Contained()       error
Contains()        []Resource
TagContained()    error
TagContains()     error
```

```go
type struct Resource {
  //Mehtod | returns
}
NetContained()    error
NetContains()     error 
Contained()       []Group // Allways returns a single group
Contains()        error
TagContained()    []Tag
TagContains()     error
```


```go
type struct Tag {
  //Mehtod | returns
}
NetContained()    error
NetContains()     error 
Contained()       error
Contains()        error
TagContained()    error
TagContains()     []Resource
```

### YafManager Interface
| Types        | NetContained | NetContains | Contained | Contains | TagContained | TagContains |
|--------------|---------------|--------------|------------|-----------|---------------|--------------|
| NetGroup     | error         | []NetResource | error     | error    | error         | error        |
| Group        | error         | error        | error     | []Resource | error       | error        |
| Tag          | error         | error        | error     | error    | error         | []Resource   |
| NetResource  | []NetGroup    | error        | error     | error    | error         | error        |
| Resource     | error         | error        | []Group   | error    | []Tag         | error        |




### YafGroupManager Interface
| Types        | Contained | Contains       | 
|--------------|---------- |----------      |
| Group        | error     | []Resource     |
| Tag          | error     | []Resource     |

### YafNetGroupManager Interface
| Types        | Contained | Contains       | 
|--------------|---------- |----------      |
| NetGroup     | error     | []NetResource  |


### YafResourceManager Interface
| Types        | Contained    | Contains      | TagContained | TagContains | 
|--------------|----------    |----------     |----------    |----------    |
| Resource     | []Group      | error         | []Tag        |error   |



## Interface v2

### YafManager Interface
| Types        | Contained        | Contains              | 
|--------------|----------        |----------             |
| NetGroup     | []interface{}    | []interface{}         |
| Group        | []interface{}    | []interface{}         |
| Tag          | []interface{}    | []interface{}         |
| NetResource  | []interface{}    | []interface{}         |
| Resource     | []interface{}    | []interface{}         |

### ResourceManager Interface 
Interface here because it could return []Tags or []Groups
| Types        | Contained      | Contains      |
|--------------|----------      |----------     |
| Resource     | []interface{}  | error         |
| NetResource  | []interface{}  | error         |


### GroupManager Interface
Interface here just to have possibility in future make a nested groups
Meaning 
| Types        | Contained          | Contains       | 
|--------------|----------          |----------      |
| Group        | []interface{}      | []Resource     |
| Tag          | []interface{}      | []Resource     |


### NetGroupManager Interface
Interface here just to have possibility in future make a nested groups
| Types        | Contained          | Contains       | 
|--------------|----------          |----------      |
| NetGroup     | []interface{}      | []NetResource  |
