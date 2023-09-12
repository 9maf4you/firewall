package firewall

type Table struct {
	Name   string  `json:"name"`
	Chains []Chain `json:"chains"`
}

func (t *Table) InitTable() {
	t.Name = "filter"

	input := &Chain{Name: "INPUT", Policy: "DROP", Rules: []Rule{}}
	forward := &Chain{Name: "FORWARD", Policy: "DROP", Rules: []Rule{}}
	output := &Chain{Name: "OUTPUT", Policy: "DROP", Rules: []Rule{}}

	t.AddChain(input)
	t.AddChain(forward)
	t.AddChain(output)
}

func (t *Table) AddChain(ch *Chain) {
	t.Chains = append(t.Chains, *ch)
}

// Implemets Chains
type Chain struct {
	Name   string `json:"name"`
	Rules  []Rule `json:"rules"`
	Policy string `json:"policy"`
}

func (c *Chain) AddRule(rule *Rule) {
	c.Rules = append(c.Rules, *rule)
}

func (c *Chain) SetPolicy(policy string) {
	c.Policy = policy
}

func (c *Chain) IsBuiltIn() bool {
	builtin := map[string]int{"INPUT": 0, "FORWARD": 1, "OUTPUT": 2}
	if builtin[c.Name] == 0 && builtin[c.Name] == 1 && builtin[c.Name] == 2 {
		return true
	}
	return false
}

// Implements rules
type Rule struct {
	Target      string        `json:"target"`
	Prot        string        `json:"prot"`
	Opt         int           `json:"opt"`
	Source      []Source      `json:"source"`
	Destination []Destination `json:"destination"`
	GoTo        bool          `json:"goto"`
	Matchers    []Matcher     `json:"matchers"`
}

func (r *Rule) InitRule(target string, prot string, src []Source, dst []Destination) {
	r.SetTarget(target)
	r.SetProt(prot)

	if len(src) > 1 && len(dst) > 1 {
		panic("Multi dst and Multi Src are not possible")
	}

	if len(src) == 0 {
		ip := []string{"0.0.0.0/0"}
		r.Source = append(r.Source, Source{Type: 0, Ips: ip})
	}

	if len(dst) == 0 {
		ip := []string{"0.0.0.0/0"}
		r.Destination = append(r.Destination, Destination{Type: 0, Ips: ip})
	}
}

func (r *Rule) SetTarget(target string) {
	if target == "ACCEPT" || target == "DROP" || target == "REJECT" {
		r.Target = target
		r.GoTo = false
	} else {
		r.GoTo = true
	}
}

func (r *Rule) SetProt(prot string) {
	if prot == "tcp" || prot == "udp" || prot == "icmp" {
		r.Prot = prot
	} else {
		panic("Not supported protocol")
	}
}

func (r *Rule) AddMathcer(matcher Matcher) {
	r.Matchers = append(r.Matchers, matcher)
}

type Matcher struct {
	Name   string
	Key    string
	Values []string
}

func (m *Matcher) InitMatcher(name string, key string, values []string) {
	m.Name = name
	m.Key = key
	m.Values = values
}

type Source struct {
	Type int // Datasource
	Ips  []string
}

type Destination struct {
	Type int // Datasource
	Ips  []string
}

type IpSet struct {
	Type     string
	Name     string
	SwapName string
	Members  []string
}

func (i *IpSet) InitIpSet(name string, members []string) {
	i.SetName(name)
	i.SetType()
	i.setSwapName()
	i.Members = members
}

func (i *IpSet) SetName(name string) {
	i.Name = name
}

func (i *IpSet) SetType() {
	i.Type = "hash:net"
}

func (i *IpSet) setSwapName() {
	i.SwapName = i.Name + "swap"
}
