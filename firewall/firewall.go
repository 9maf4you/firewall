package firewall

import "gorm.io/gorm"

const (
	INPUT   = "INPUT"
	FORWARD = "FORWARD"
	OUTPUT  = "OUTPUT"
	DROP    = "DROP"
	ACCEPT  = "ACCEPT"
)

type Table struct {
	Name   string  `json:"name"`
	Chains []Chain `json:"chains"`
}

func (t *Table) InitTable() {

	t.Name = "filter"

	input := &Chain{Name: INPUT, Policy: DROP, Rules: []Rule{}}
	forward := &Chain{Name: FORWARD, Policy: DROP, Rules: []Rule{}}
	output := &Chain{Name: OUTPUT, Policy: DROP, Rules: []Rule{}}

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

func (c *Chain) AddRule(rule Rule) {
	c.Rules = append(c.Rules, rule)
}

func (c *Chain) SetPolicy(policy string) {
	c.Policy = policy
}

func (c *Chain) IsBuiltIn() bool {
	if c.Name == INPUT && c.Name == FORWARD && c.Name == OUTPUT {
		return true
	}
	return false
}

// Implements rules
type Rule struct {
	gorm.Model  `json:"-"`
	TrafikKind  uint          `json:"-"` // 0 is for INPUT, 1 - FORWARD, 2 - OUTPUT
	Target      string        `json:"target"`
	Prot        string        `json:"prot"`
	Opt         int           `json:"opt"`
	Source      []Source      `json:"source" gorm:"ForeignKey:RuleID"`
	Destination []Destination `json:"destination" gorm:"ForeignKey:RuleID"`
	GoTo        bool          `json:"goto"`
	Matchers    []Matcher     `json:"matchers" gorm:"ForeignKey:RuleID"`
	//Approved    bool
}

func (r *Rule) InitRule(target string,
	prot string,
	src []Source,
	dst []Destination,
	matcher []Matcher) {
	r.SetTarget(target)
	r.SetProt(prot)

	if len(src) > 1 && len(dst) > 1 {
		panic("Multi dst and Multi Src are not possible")
	}

	if len(src) == 0 && len(dst) == 0 {
		panic("Empty src is not supported")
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
	gorm.Model
	ID     uint `gorm:"primary_key"`
	RuleID uint
	Name   string
	Key    string
	Values string
}

func (m *Matcher) InitMatcher(name string, key string, values string) {
	m.Name = name
	m.Key = key
	m.Values = values
}

type Source struct {
	gorm.Model `json:"-"`
	ID         uint   `json:"-" gorm:"primary_key"`
	RuleID     uint   `json:"-"`
	DataSource int    `json:"-" json:"ds"`
	Type       int    `json:"-" json:"type"` //ip, network, vlan, group, tags, etc
	Value      string `json:"name"`
}

func (s *Source) InitSource(ds int, stype int, value string) {
	s.DataSource = ds
	s.Type = stype
	s.Value = value
}

type Destination struct {
	gorm.Model `json:"-"`
	ID         uint   `json:"-" gorm:"primary_key"`
	RuleID     uint   `json:"-"`
	DataSource int    `json:"-" json:"ds"`
	Type       int    `json:"-" json:"type"` //ip, network, vlan, group, tags, etc
	Value      string `json:"name"`
}

func (d *Destination) InitDestination(ds int, dtype int, value string) {
	d.DataSource = ds
	d.Type = dtype
	d.Value = value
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
