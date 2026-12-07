package core

import (
	"encoding/json"
	"errors"
	"io"
	"log"

	"nyra-nexus/desktop/internal/wire"
)

type Health struct {
	ProtocolVersion int    `json:"protocolVersion"`
	SchemaVersion   int    `json:"schemaVersion"`
	Execution       string `json:"execution"`
}

type RegisterParams struct {
	Name string `json:"name"`
	Root string `json:"root"`
}

type ProjectCursor struct {
	After string `json:"after"`
}

type EventCursor struct {
	After int64 `json:"after"`
}

// Serve accepts exactly one desktop peer through its inherited standard I/O.
// The parent owns the lifetime of those handles. No address or server is exposed.
func Serve(store *Store, input io.Reader, output io.Writer) error {
	reader := wire.NewReader(input)
	var lastID uint64
	for {
		var request wire.Request
		if err := reader.Read(&request); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		reply := wire.Response{Version: wire.Version, ID: request.ID}
		if request.Version != wire.Version || request.ID <= lastID ||
			(lastID == 0 && request.Method != "engine.hello") {
			reply.Error = "incompatible IPC handshake or request sequence"
			return wire.Write(output, reply)
		}
		lastID = request.ID
		result, err := store.dispatch(request)
		if err != nil {
			reply.Error = err.Error()
		} else if reply.Result, err = json.Marshal(result); err != nil {
			return err
		}
		if err := wire.Write(output, reply); err != nil {
			return err
		}
	}
}

func (s *Store) dispatch(request wire.Request) (any, error) {
	switch request.Method {
	case "engine.hello":
		return Health{ProtocolVersion: wire.Version, SchemaVersion: SchemaVersion, Execution: "unavailable"}, nil
	case "projects.list":
		var params ProjectCursor
		if err := wire.Decode(request.Params, &params); err != nil || len(params.After) > 32 {
			return nil, errors.New("invalid project cursor")
		}
		result, err := s.Projects(params.After)
		return storageResult(result, err)
	case "debug.list":
		return s.debug.snapshot(), nil
	case "providers.credentialStatus":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid profile ID")
		}
		return s.credentialStatus(id)
	case "providers.configureCredential":
		var p CredentialSettings
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid credential settings")
		}
		return struct{}{}, s.configureCredential(p)
	case "projects.catalog":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid project ID")
		}
		return s.SourceCatalog(id)
	case "providers.statuses":
		var ids []string
		if wire.Decode(request.Params, &ids) != nil {
			return nil, errors.New("invalid provider IDs")
		}
		return s.ProviderStatuses(ids)
	case "projects.folder":
		var p struct {
			Name   string `json:"name"`
			Root   string `json:"root"`
			Create bool   `json:"create"`
		}
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid folder fields")
		}
		return s.Folder(p.Name, p.Root, p.Create)
	case "projects.create":
		var p RegisterParams
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid project fields")
		}
		return s.CreateProject(p.Name, p.Root)
	case "system.sample":
		return s.meter.sample(), nil
	case "teams.list":
		return s.Teams()
	case "teams.get":
		var id string
		if wire.Decode(request.Params, &id) != nil || len(id) != 32 {
			return nil, errors.New("invalid team ID")
		}
		return s.teamSpec(id)
	case "teams.save":
		var p TeamSpec
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid team")
		}
		return s.SaveTeam(p)
	case "teams.remove":
		var id string
		if wire.Decode(request.Params, &id) != nil || len(id) != 32 {
			return nil, errors.New("invalid team ID")
		}
		return struct{}{}, s.RemoveTeam(id)
	case "team.start":
		var p TeamRunParams
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid team run")
		}
		return s.StartTeam(p)
	case "team.resumeInfo":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid checkpoint ID")
		}
		return s.ResumeInfo(id)
	case "team.resume":
		var p ResumeRequest
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid resume request")
		}
		return s.ResumeTeam(p)
	case "team.history":
		return s.RunHistory()
	case "team.get":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid run ID")
		}
		return s.GetTeamRun(id)
	case "team.proposal":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid run ID")
		}
		return s.GetProposal(id)
	case "team.export":
		var p ExportParams
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid export parameters")
		}
		return struct{}{}, s.ExportProposal(p)
	case "team.status":
		return s.TeamStatus()
	case "team.cancel":
		return struct{}{}, s.CancelTeam()
	case "projects.register":
		var params RegisterParams
		if err := wire.Decode(request.Params, &params); err != nil {
			return nil, errors.New("invalid project fields")
		}
		return s.Register(params.Name, params.Root)
	case "events.replay":
		var params EventCursor
		if err := wire.Decode(request.Params, &params); err != nil || params.After < 0 {
			return nil, errors.New("invalid event cursor")
		}
		result, err := s.Events(params.After)
		return storageResult(result, err)
	case "providers.list":
		var params ProjectCursor
		if err := wire.Decode(request.Params, &params); err != nil || len(params.After) > 32 {
			return nil, errors.New("invalid provider cursor")
		}
		result, err := s.Providers(params.After)
		return storageResult(result, err)
	case "providers.save":
		var item Provider
		if err := wire.Decode(request.Params, &item); err != nil || len(item.ID) > 32 {
			return nil, errors.New("invalid provider profile")
		}
		return s.SaveProvider(item)
	case "providers.remove":
		var id string
		if err := wire.Decode(request.Params, &id); err != nil || len(id) != 32 {
			return nil, errors.New("invalid provider ID")
		}
		return struct{}{}, s.RemoveProvider(id)
	case "providers.check":
		var endpoint string
		if err := wire.Decode(request.Params, &endpoint); err != nil {
			return nil, errors.New("invalid provider endpoint")
		}
		return CheckProvider(endpoint)
	case "providers.credential":
		var p ProviderCredential
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid credential request")
		}
		return struct{}{}, s.SetCredential(p)
	case "providers.discover":
		var p DiscoveryParams
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid discovery request")
		}
		return s.Discover(p)
	case "chat.start":
		var p ChatParams
		if wire.Decode(request.Params, &p) != nil {
			return nil, errors.New("invalid chat request")
		}
		return s.StartChat(p)
	case "chat.status":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid chat ID")
		}
		return s.ChatStatus(id)
	case "chat.cancel":
		var id string
		if wire.Decode(request.Params, &id) != nil {
			return nil, errors.New("invalid chat ID")
		}
		return struct{}{}, s.CancelChat(id)
	default:
		return nil, errors.New("unknown IPC method")
	}
}

func storageResult(value any, err error) (any, error) {
	if err != nil {
		log.Print("registry query failed")
		return nil, errors.New("registry query failed")
	}
	return value, nil
}
