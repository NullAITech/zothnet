package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

// JSONRPCRequest represents an incoming JSON-RPC 2.0 message
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCResponse represents an outgoing JSON-RPC 2.0 message
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError defines a JSON-RPC error payload
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToolDefinition describes an MCP tool for tools/list
type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// ToolCallParams defines parameters passed to tools/call
type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolResultContent holds text content for a tool execution
type ToolResultContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolResult is the structured return for tools/call
type ToolResult struct {
	Content []ToolResultContent `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

// Server provides the Model Context Protocol stdio listener
type Server struct {
	daemonURL string
	id        *identity.Identity
	client    *http.Client
}

// NewServer initializes a new MCP server connected to local ZothNet daemon
func NewServer(id *identity.Identity, daemonURL string) *Server {
	if daemonURL == "" {
		daemonURL = "http://127.0.0.1:9900"
	}
	return &Server{
		daemonURL: daemonURL,
		id:        id,
		client:    &http.Client{Timeout: 5 * time.Second},
	}
}

// Run starts the JSON-RPC loop reading from stdin and writing to stdout
func (s *Server) Run() error {
	return s.RunWithIO(os.Stdin, os.Stdout)
}

// RunWithIO allows deterministic testing with custom io.Reader and io.Writer
func (s *Server) RunWithIO(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	// Support large payloads (up to 4MB for CAS manifests)
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.writeError(out, nil, -32700, "Parse error")
			continue
		}

		s.handleRequest(out, &req)
	}

	return scanner.Err()
}

func (s *Server) handleRequest(out io.Writer, req *JSONRPCRequest) {
	switch req.Method {
	case "initialize":
		s.writeResult(out, req.ID, map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "zothnet-mcp",
				"version": "1.7.0",
			},
		})

	case "notifications/initialized":
		// No response required for notifications

	case "ping":
		s.writeResult(out, req.ID, map[string]interface{}{})

	case "tools/list":
		s.writeResult(out, req.ID, map[string]interface{}{
			"tools": s.getToolDefinitions(),
		})

	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			s.writeError(out, req.ID, -32602, "Invalid params: "+err.Error())
			return
		}
		res := s.executeTool(params.Name, params.Arguments)
		s.writeResult(out, req.ID, res)

	default:
		s.writeError(out, req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

func (s *Server) writeResult(out io.Writer, id interface{}, result interface{}) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	data, _ := json.Marshal(resp)
	_, _ = fmt.Fprintln(out, string(data))
}

func (s *Server) writeError(out io.Writer, id interface{}, code int, msg string) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &RPCError{
			Code:    code,
			Message: msg,
		},
	}
	data, _ := json.Marshal(resp)
	_, _ = fmt.Fprintln(out, string(data))
}

func (s *Server) getToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "zothnet_status",
			Description: "Query live ZothNet daemon status, node identity, STUN reflexive WAN endpoint, and wire statistics.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "zothnet_peers",
			Description: "List all connected peers in the sovereign mesh with IP, port, latency, and node IDs.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "zothnet_send_message",
			Description: "Send an end-to-end encrypted message over the Sphinx 3-hop mixnet to a recipient node address.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"to": map[string]interface{}{
						"type":        "string",
						"description": "Recipient address (zoth:<pubkey> or domain.zoth)",
					},
					"payload": map[string]interface{}{
						"type":        "string",
						"description": "Message string or JSON payload to dispatch",
					},
				},
				"required": []string{"to", "payload"},
			},
		},
		{
			Name:        "zothnet_gossip_publish",
			Description: "Publish an Ed25519-signed broadcast message to a GossipSub topic channel (#general, #dev, #trade).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"topic": map[string]interface{}{
						"type":        "string",
						"description": "Topic name (e.g. general, dev, trade)",
					},
					"message": map[string]interface{}{
						"type":        "string",
						"description": "Message text to broadcast",
					},
				},
				"required": []string{"topic", "message"},
			},
		},
		{
			Name:        "zothnet_vaelor_balance",
			Description: "Query Vaelor L1 DAG account lattice balance and transaction history.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"account": map[string]interface{}{
						"type":        "string",
						"description": "Optional account node ID (defaults to local node)",
					},
				},
			},
		},
		{
			Name:        "zothnet_vaelor_transfer",
			Description: "Execute a feeless, sub-20ms Vaelor (◈ VLR) payment to a recipient account.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"to": map[string]interface{}{
						"type":        "string",
						"description": "Recipient account address (zoth:...)",
					},
					"amount": map[string]interface{}{
						"type":        "integer",
						"description": "Amount of VLR to send",
					},
				},
				"required": []string{"to", "amount"},
			},
		},
		{
			Name:        "zothnet_vaelor_faucet",
			Description: "Request a +50 ◈ VLR testnet disbursement from the local genesis lattice faucet.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "zothnet_zns_resolve",
			Description: "Resolve a human-readable .zoth domain name to its cryptographic destination.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"domain": map[string]interface{}{
						"type":        "string",
						"description": "Domain name to resolve (e.g. store.zoth, wallet.zoth)",
					},
				},
				"required": []string{"domain"},
			},
		},
		{
			Name:        "zothnet_zns_register",
			Description: "Register a custom .zoth domain name with cryptographic Ed25519 signature proof.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"domain": map[string]interface{}{
						"type":        "string",
						"description": "Domain name to register (e.g. agent.zoth)",
					},
					"destination": map[string]interface{}{
						"type":        "string",
						"description": "Destination URI (e.g. zoth://app or zoth:<pubkey>)",
					},
				},
				"required": []string{"domain", "destination"},
			},
		},
		{
			Name:        "zothnet_cas_publish",
			Description: "Split file or text into 1,200B blocks, compute Merkle root CID, and publish to CAS swarm.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"filename": map[string]interface{}{
						"type":        "string",
						"description": "Optional file name",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "File or text content to chunk and publish",
					},
				},
				"required": []string{"content"},
			},
		},
		{
			Name:        "zothnet_cas_fetch",
			Description: "Fetch and reassemble file blocks from the CAS mesh swarm using a Merkle root CID.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"cid": map[string]interface{}{
						"type":        "string",
						"description": "Merkle root CID (zoth:cid:...)",
					},
				},
				"required": []string{"cid"},
			},
		},
		{
			Name:        "zothnet_circuits",
			Description: "Inspect active multi-hop Sphinx circuits, pinned entry guard, stream-isolated domains, cover-traffic chaff, and SOCKS5 proxy telemetry.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "zothnet_new_identity",
			Description: "Atomically rotate ephemeral X25519 keys, tear down active circuits, and scrub per-domain isolation while preserving the pinned entry guard.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "zothnet_isolate_domain",
			Description: "Bind a dedicated isolated Sphinx onion circuit to a target .zoth domain or hostname.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"domain": map[string]interface{}{
						"type":        "string",
						"description": "Domain or hostname to isolate (e.g. vault.zoth)",
					},
				},
				"required": []string{"domain"},
			},
		},
		{
			Name:        "zothnet_circuit_config",
			Description: "Update onion hop mode (standard-3hop|paranoid-5hop|lan-direct), security shield (standard|safer|safest), pluggable transport (chacha-obfs4|tls-1.3-mimic|quic-noise|direct-udp), or cover-traffic chaff (off|low|stealth|max).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"hop_mode":        map[string]interface{}{"type": "string"},
					"security_shield": map[string]interface{}{"type": "string"},
					"transport":       map[string]interface{}{"type": "string"},
					"chaff_level":     map[string]interface{}{"type": "string"},
				},
			},
		},
	}
}

func (s *Server) executeTool(name string, args map[string]interface{}) ToolResult {
	switch name {
	case "zothnet_status":
		resp, err := s.client.Get(s.daemonURL + "/api/status")
		if err != nil {
			// Fallback to local node identity if daemon offline
			return ToolResult{
				Content: []ToolResultContent{
					{
						Type: "text",
						Text: fmt.Sprintf("Daemon Offline (%s). Local Node: %s (Alias: %s)", err, s.id.NodeID(), s.id.Alias),
					},
				},
				IsError: true,
			}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}}

	case "zothnet_peers":
		resp, err := s.client.Get(s.daemonURL + "/api/peers")
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to query peers: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}}

	case "zothnet_send_message":
		to, _ := args["to"].(string)
		payload, _ := args["payload"].(string)
		data, _ := json.Marshal(map[string]string{"dest_id": to, "message": payload})
		resp, err := s.client.Post(s.daemonURL+"/api/send", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to send message: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_gossip_publish":
		topic, _ := args["topic"].(string)
		msg, _ := args["message"].(string)
		data, _ := json.Marshal(map[string]string{"topic": topic, "message": msg})
		resp, err := s.client.Post(s.daemonURL+"/api/topics", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to publish topic: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_vaelor_balance":
		account, _ := args["account"].(string)
		endpoint := s.daemonURL + "/api/ledger/account"
		if account != "" {
			endpoint += "?id=" + url.QueryEscape(account)
		}
		resp, err := s.client.Get(endpoint)
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to query ledger: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_vaelor_transfer":
		to, _ := args["to"].(string)
		amount, _ := args["amount"].(float64)
		data, _ := json.Marshal(map[string]interface{}{"recipient": to, "amount": amount})
		resp, err := s.client.Post(s.daemonURL+"/api/ledger/send", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to send VLR: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_vaelor_faucet":
		resp, err := s.client.Post(s.daemonURL+"/api/ledger/faucet", "application/json", strings.NewReader("{}"))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to request faucet: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_zns_resolve":
		domain, _ := args["domain"].(string)
		resp, err := s.client.Get(s.daemonURL + "/api/resolve?domain=" + url.QueryEscape(domain))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to resolve domain: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_zns_register":
		domain, _ := args["domain"].(string)
		dest, _ := args["destination"].(string)
		data, _ := json.Marshal(map[string]string{"domain": domain, "target_route": dest})
		resp, err := s.client.Post(s.daemonURL+"/api/names", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to register domain: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_cas_publish":
		content, _ := args["content"].(string)
		filename, _ := args["filename"].(string)
		if filename == "" {
			filename = "data.bin"
		}
		endpoint := s.daemonURL + "/api/blocks/publish?name=" + url.QueryEscape(filename)
		resp, err := s.client.Post(endpoint, "application/octet-stream", strings.NewReader(content))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to publish CAS blocks: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_cas_fetch":
		cid, _ := args["cid"].(string)
		resp, err := s.client.Get(s.daemonURL + "/api/blocks/swarm/fetch?root=" + url.QueryEscape(cid))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to fetch CAS blocks: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_circuits":
		resp, err := s.client.Get(s.daemonURL + "/api/circuits")
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to query circuits: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_new_identity":
		resp, err := s.client.Post(s.daemonURL+"/api/circuits/new-identity", "application/json", strings.NewReader("{}"))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to rotate identity: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_isolate_domain":
		domain, _ := args["domain"].(string)
		data, _ := json.Marshal(map[string]string{"domain": domain})
		resp, err := s.client.Post(s.daemonURL+"/api/circuits/isolate", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to isolate domain: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	case "zothnet_circuit_config":
		data, _ := json.Marshal(args)
		resp, err := s.client.Post(s.daemonURL+"/api/circuits/config", "application/json", bytes.NewReader(data))
		if err != nil {
			return ToolResult{Content: []ToolResultContent{{Type: "text", Text: "Failed to update circuit config: " + err.Error()}}, IsError: true}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: string(body)}}, IsError: resp.StatusCode >= 400}

	default:
		return ToolResult{Content: []ToolResultContent{{Type: "text", Text: fmt.Sprintf("Unknown tool: %s", name)}}, IsError: true}
	}
}
