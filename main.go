package main

type Table struct {
	Name   string
	Chains []Chain
}

func InitTable(name string) Table {
	t := Table{}
	t.Name = "filter"

	input := Chain{Name: "INPUT", Policy: "DROP"}
	forward := Chain{Name: "FORWARD", Policy: "DROP"}
	output := Chain{Name: "OUTPUT", Policy: "DROP"}

	t.AddChain(input)
	t.AddChain(forward)
	t.AddChain(output)

	return t
}

func (t *Table) AddChain(ch Chain) {
	t.Chains = append(t.Chains, ch)
}

// Implemets Chains
type Chain struct {
	Name   string
	Rules  []Rule
	Policy string
}

func (c *Chain) AddRule(rule Rule) {
	c.Rules = append(c.Rules, rule)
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
	Target      string
	Prot        string
	Opt         int
	Source      []Source
	Destination []Destination
	GoTo        bool
}

func InitRule(target string, prot string, src []Source, dst []Destination) Rule {
	r := Rule{}
	r.SetProt(target)
	r.SetProt(prot)
	if len(src) > 1 && len(dst) > 1 {
		panic("Multi dst and Multi Src are not possible")
	}
	return r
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
		r.SetProt(prot)
	} else {
		panic("Not supported protocol")
	}
}

type Source struct {
	Ips []string
}

type Destination struct {
	Ips []string
}
