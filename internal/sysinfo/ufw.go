package sysinfo

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type UFWStatusName string

const (
	UFWStatusNameActive   UFWStatusName = "active"
	UFWStatusNameInactive UFWStatusName = "inactive"
)

type UFWDefaultPolicyName string

const (
	UFWDefaultPolicyNameAllow  UFWDefaultPolicyName = "allow"
	UFWDefaultPolicyNameDeny   UFWDefaultPolicyName = "deny"
	UFWDefaultPolicyNameReject UFWDefaultPolicyName = "reject"
)

type UFWRuleAction string

const (
	UFWRuleActionAllow  UFWRuleAction = "ALLOW"
	UFWRuleActionDeny   UFWRuleAction = "DENY"
	UFWRuleActionReject UFWRuleAction = "REJECT"
)

type UFWDirection string

const (
	UFWDirectionIn  UFWDirection = "IN"
	UFWDirectionOut UFWDirection = "OUT"
)

type UFWProtocol string

const (
	UFWProtocolTCP     UFWProtocol = "tcp"
	UFWProtocolUDP     UFWProtocol = "udp"
	UFWProtocolUnknown UFWProtocol = "unknown"
)

type UFWIPVersion string

const (
	UFWIPVersionV4 UFWIPVersion = "v4"
	UFWIPVersionV6 UFWIPVersion = "v6"
)

type UFWRule struct {
	Ports     []int  // List of ports (or port range endpoints)
	PortRange string // Port range as string (e.g., "8000:9000"), empty if single port
	Rule      UFWRuleAction
	Direction UFWDirection
	Protocols []UFWProtocol
	IPVersion UFWIPVersion
}

type UFWStatus struct {
	Status     UFWStatusName
	DefaultIn  UFWDefaultPolicyName
	DefaultOut UFWDefaultPolicyName
	Rules      []UFWRule
}

func GetUFWStatus() (*UFWStatus, error) {
	status := &UFWStatus{
		Rules: []UFWRule{},
	}

	cmd := exec.Command("ufw", "status", "verbose")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ufw not found or error: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	inRulesSection := false
	headerSkipped := false

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if i == 0 {
			if strings.Contains(strings.ToLower(line), "active") {
				status.Status = UFWStatusNameActive
			} else {
				status.Status = UFWStatusNameInactive
			}
		}

		if strings.HasPrefix(line, "Default:") {
			parts := strings.Fields(line)
			for j, part := range parts {
				if strings.Contains(part, "(incoming)") && j > 0 {
					policy := strings.TrimSuffix(parts[j-1], ",")
					status.DefaultIn = UFWDefaultPolicyName(strings.ToLower(policy))
				}
				if strings.Contains(part, "(outgoing)") && j > 0 {
					policy := strings.TrimSuffix(parts[j-1], ",")
					status.DefaultOut = UFWDefaultPolicyName(strings.ToLower(policy))
				}
			}
		}

		if strings.Contains(line, "To") && strings.Contains(line, "Action") && strings.Contains(line, "From") {
			inRulesSection = true
			headerSkipped = false
			continue
		}

		if inRulesSection {
			if strings.HasPrefix(line, "--") || strings.HasPrefix(line, "---") {
				headerSkipped = true
				continue
			}

			if headerSkipped {
				rule := parseUFWRule(line)
				if rule != nil {
					status.Rules = append(status.Rules, *rule)
				}
			}
		}
	}

	return status, nil
}

func (u *UFWStatus) String() string {
	sb := strings.Builder{}
	sb.WriteString("UFW Status:\n")
	sb.WriteString(fmt.Sprintf("Status: %s\n", u.Status))
	sb.WriteString(fmt.Sprintf("Default In: %s\n", u.DefaultIn))
	sb.WriteString(fmt.Sprintf("Default Out: %s\n", u.DefaultOut))
	sb.WriteString("Rules:\n")
	for _, rule := range u.Rules {
		sb.WriteString(rule.String() + "\n")
	}
	return sb.String()
}

func (r *UFWRule) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s ", r.Rule))
	if r.PortRange != "" {
		sb.WriteString(fmt.Sprintf("port Range: %s", r.PortRange))
	} else {
		sb.WriteString(fmt.Sprintf("ports: %v", r.Ports))
	}
	if r.Direction != "" {
		sb.WriteString(fmt.Sprintf(" %s ", r.Direction))
	}
	if len(r.Protocols) > 0 {
		sb.WriteString(fmt.Sprintf("for %s ", r.Protocols))
	}
	if r.IPVersion != "" {
		sb.WriteString(fmt.Sprintf("IP %s ", r.IPVersion))
	}
	return sb.String()
}

func parseUFWRule(line string) *UFWRule {
	line = strings.TrimSpace(line)

	if !strings.Contains(line, "ALLOW") && !strings.Contains(line, "DENY") && !strings.Contains(line, "REJECT") {
		return nil
	}

	rule := &UFWRule{
		Protocols: []UFWProtocol{},
		IPVersion: UFWIPVersionV4,
	}

	fields := strings.Fields(line)
	if len(fields) < 2 {
		return nil
	}

	fieldIndex := 0

	if strings.HasPrefix(fields[0], "[") {
		fieldIndex = 1
	}

	if fieldIndex >= len(fields) {
		return nil
	}

	toField := fields[fieldIndex]
	if toField == "" {
		return nil
	}

	if fieldIndex+1 < len(fields) && fields[fieldIndex+1] == "(v6)" {
		rule.IPVersion = UFWIPVersionV6
	} else if strings.Contains(toField, "(v6)") {
		rule.IPVersion = UFWIPVersionV6
		toField = strings.ReplaceAll(toField, "(v6)", "")
		toField = strings.TrimSpace(toField)
	}

	parsePortAndProtocol(toField, rule)

	actionFieldIndex := fieldIndex + 1
	if actionFieldIndex < len(fields) && fields[actionFieldIndex] == "(v6)" {
	}
	if actionFieldIndex >= len(fields) {
		return nil
	}

	actionField := fields[actionFieldIndex]

	parseAction(actionField, rule)

	directionFieldIndex := actionFieldIndex + 1
	if directionFieldIndex < len(fields) {
		directionField := strings.ToUpper(fields[directionFieldIndex])
		if directionField == "IN" {
			rule.Direction = UFWDirectionIn
		} else if directionField == "OUT" {
			rule.Direction = UFWDirectionOut
		} else {
			actionUpper := strings.ToUpper(actionField)
			if strings.Contains(actionUpper, "IN") {
				rule.Direction = UFWDirectionIn
			} else if strings.Contains(actionUpper, "OUT") {
				rule.Direction = UFWDirectionOut
			} else {
				rule.Direction = UFWDirectionIn
			}
		}
	} else {
		actionUpper := strings.ToUpper(actionField)
		if strings.Contains(actionUpper, "IN") {
			rule.Direction = UFWDirectionIn
		} else if strings.Contains(actionUpper, "OUT") {
			rule.Direction = UFWDirectionOut
		} else {
			rule.Direction = UFWDirectionIn
		}
	}

	fromFieldIndex := directionFieldIndex + 1
	if fromFieldIndex < len(fields) {
		for i := fromFieldIndex; i < len(fields); i++ {
			if strings.Contains(fields[i], "(v6)") {
				rule.IPVersion = UFWIPVersionV6
				break
			}
		}
	}

	return rule
}

func parsePortAndProtocol(field string, rule *UFWRule) {
	field = strings.TrimSpace(field)

	if field == "Anywhere" {
		return
	}

	portProtocolRegex := regexp.MustCompile(`^(\d+(?::\d+)?)/(tcp|udp)$`)
	matches := portProtocolRegex.FindStringSubmatch(field)
	if len(matches) == 3 {
		portSpec := matches[1]
		protocol := matches[2]

		switch protocol {
		case "tcp":
			rule.Protocols = append(rule.Protocols, UFWProtocolTCP)
		case "udp":
			rule.Protocols = append(rule.Protocols, UFWProtocolUDP)
		default:
			rule.Protocols = append(rule.Protocols, UFWProtocolUnknown)
		}

		if strings.Contains(portSpec, ":") {
			parts := strings.Split(portSpec, ":")
			if len(parts) == 2 {
				start, err1 := strconv.Atoi(parts[0])
				end, err2 := strconv.Atoi(parts[1])
				if err1 == nil && err2 == nil {
					rule.Ports = []int{start, end}
					rule.PortRange = portSpec
				}
			}
		} else {
			port, err := strconv.Atoi(portSpec)
			if err == nil {
				rule.Ports = []int{port}
			}
		}
	} else {
		portOnlyRegex := regexp.MustCompile(`^(\d+(?::\d+)?)$`)
		matches := portOnlyRegex.FindStringSubmatch(field)
		if len(matches) == 2 {
			portSpec := matches[1]
			if strings.Contains(portSpec, ":") {
				parts := strings.Split(portSpec, ":")
				if len(parts) == 2 {
					start, err1 := strconv.Atoi(parts[0])
					end, err2 := strconv.Atoi(parts[1])
					if err1 == nil && err2 == nil {
						rule.Ports = []int{start, end}
						rule.PortRange = portSpec
					}
				}
			} else {
				port, err := strconv.Atoi(portSpec)
				if err == nil {
					rule.Ports = []int{port}
				}
			}
			rule.Protocols = []UFWProtocol{UFWProtocolTCP, UFWProtocolUDP}
		}
	}
}

func parseAction(field string, rule *UFWRule) {
	field = strings.ToUpper(field)
	if strings.Contains(field, "ALLOW") {
		rule.Rule = UFWRuleActionAllow
	} else if strings.Contains(field, "DENY") {
		rule.Rule = UFWRuleActionDeny
	} else if strings.Contains(field, "REJECT") {
		rule.Rule = UFWRuleActionReject
	}
}
