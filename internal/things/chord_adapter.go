package things

import (
	"github.com/MichaelKinsy/PiG/chord/next/contracts"
)

// Chord contract names and registry names matching upstream apps/p4/plugins/things exactly.
// A later step binds these contracts onto PiG's chord/next/host once Chord supports native ticks
// (see PiG gap note: chord/next/contracts in PiG v0.9.0 has Grantable + Flags, not upstream ticks/tickMapping).

// 18 upstream remote contract names (plugin-things.jsonl rows 44-61).
const (
	ContractDefaultApp        = "p4.things.default-app"
	ContractGroup             = "p4.things.group"
	ContractKinds             = "p4.things.kinds"
	ContractThingsList        = "p4.things.things-list"
	ContractManagedThingsList = "p4.things.managed-things-list"
	ContractLinkableList      = "p4.things.linkable-list"
	ContractDescendantsList   = "p4.things.descendants-list"
	ContractPeopleList        = "p4.things.people-list"
	ContractPickerList        = "p4.things.picker-list"
	ContractAgentsPicker      = "p4.things.agents-picker"
	ContractArchivedList      = "p4.things.archived-list"
	ContractSelectionList     = "p4.things.selection-list"
	ContractLocate            = "p4.things.locate"
	ContractMyMarks           = "p4.things.my-marks"
	ContractMe                = "p4.things.me"
	ContractPerson            = "p4.things.person"
	ContractWhoMay            = "p4.things.who-may"
	ContractWorkspace         = "p4.things.workspace"
)

// 24 upstream local contract names (plugin-things.jsonl rows 62-85).
const (
	LocalStore             = "p4.things.store"
	LocalSecretRecords     = "p4.things.secret-records"
	LocalSecrets           = "p4.things.secrets"
	LocalThings            = "p4.things.things"
	LocalPeople            = "p4.things.people"
	LocalGives             = "p4.things.gives"
	LocalOnPath            = "p4.things.on-path"
	LocalPiWorkspace       = "p4.things.pi-workspace"
	LocalOwnerAccess       = "p4.things.owner-access"
	LocalGroupAccess       = "p4.things.group-access"
	LocalOne               = "p4.things.one"
	LocalInterfaceIdentity = "p4.things.interface-identity"
	LocalThingRows         = "p4.things.thing-rows"
	LocalLinkableRows      = "p4.things.linkable-rows"
	LocalPickerRows        = "p4.things.picker-rows"
	LocalManagedRows       = "p4.things.managed-rows"
	LocalPartyRows         = "p4.things.party-rows"
	LocalArchivedRows      = "p4.things.archived-rows"
	LocalDescendantRows    = "p4.things.descendant-rows"
	LocalLocated           = "p4.things.located"
	LocalWhoMayTable       = "p4.things.who-may-table"
	LocalSelectionSource   = "p4.things.selection-source"
	LocalWorkspaceLine     = "p4.things.workspace-line"
	LocalChildRows         = "p4.things.child-rows"
)

// Server registry names (plugin-things.jsonl rows 22-30).
const (
	RegistryAccess         = "p4.things.access"
	RegistryKinds          = "p4.things.kinds"
	RegistryInterfaces     = "p4.things.interfaces"
	RegistryWorkspaceKinds = "p4.things.workspace-kinds"
	RegistryKindHooks      = "p4.things.kind-hooks"
	RegistryMarks          = "p4.things.marks"
	RegistrySelections     = "p4.things.selections"
	RegistrySignOuts       = "p4.things.sign-outs"
	RegistryReferences     = "p4.things.references"
)

// RemoteContracts returns the declared Chord remote contract handles for the core Things contracts
// that PiG v0.9.0 chord/next/contracts can represent directly.
type RemoteContracts struct {
	DefaultApp *contracts.Contract
	Me         *contracts.Contract
	MyMarks    *contracts.Contract
	Person     *contracts.Contract
	Group      *contracts.Contract
	Workspace  *contracts.Contract
}

// DeclareRemoteContracts builds the Chord remote contract handles for the core Things contracts.
func DeclareRemoteContracts() (*RemoteContracts, error) {
	defaultApp, err := contracts.Remote(ContractDefaultApp, contracts.RemoteDeclaration{
		Version:     1,
		Params:      contracts.Params{},
		HostAddress: serverHostAddress,
		State:       []contracts.RemoteStateEntry{contracts.StateEntry("app", contracts.Union([]contracts.Schema{contracts.Str(), contracts.Nul()}))},
		Methods:     []contracts.RemoteMethodEntry{contracts.Meth("setApp", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("app", contracts.Str())), contracts.Nul())))},
		Flags:       []contracts.FlagEntry{contracts.Flag("set", Message(MsgTickSetHome))},
	})
	if err != nil {
		return nil, err
	}

	me, err := contracts.Remote(ContractMe, contracts.RemoteDeclaration{
		Version:     1,
		Params:      contracts.Params{},
		HostAddress: serverHostAddress,
		State: []contracts.RemoteStateEntry{
			contracts.StateEntry("me", contracts.Union([]contracts.Schema{
				contracts.Obj(
					contracts.Prop("kind", contracts.Lit("person")),
					contracts.Prop("person", contracts.Str()),
					contracts.Prop("name", contracts.Str()),
					contracts.Prop("owner", contracts.Bool()),
				),
				contracts.Obj(
					contracts.Prop("kind", contracts.Lit("agent")),
					contracts.Prop("session", contracts.Str()),
				),
			})),
		},
	})
	if err != nil {
		return nil, err
	}

	myMarks, err := contracts.Remote(ContractMyMarks, contracts.RemoteDeclaration{
		Version:     1,
		Params:      contracts.Params{},
		HostAddress: serverHostAddress,
		Methods: []contracts.RemoteMethodEntry{
			contracts.Meth("set", contracts.NewMethod(
				contracts.Obj(
					contracts.Prop("workspace", contracts.Str()),
					contracts.Prop("row", contracts.Str()),
					contracts.Prop("mark", contracts.Str()),
					contracts.Prop("value", contracts.Union([]contracts.Schema{contracts.Bool(), contracts.Num(), contracts.Str()})),
				),
				contracts.Nul(),
			)),
		},
	})
	if err != nil {
		return nil, err
	}

	person, err := contracts.Remote(ContractPerson, contracts.RemoteDeclaration{
		Version:     1,
		Params:      contracts.Params{contracts.Prop("person", contracts.Str())},
		HostAddress: serverHostAddress,
		State: []contracts.RemoteStateEntry{
			contracts.StateEntry("info", contracts.Obj(
				contracts.Prop("person", contracts.Str()),
				contracts.Prop("name", contracts.Str()),
				contracts.Prop("owner", contracts.Bool()),
			)),
		},
		Methods: []contracts.RemoteMethodEntry{
			contracts.Meth("renamePerson", contracts.NewGrantable(contracts.NewMethod(
				contracts.Obj(contracts.Prop("name", contracts.Str(contracts.Min(1), contracts.Max(200)))),
				contracts.Nul(),
			))),
		},
		Flags: []contracts.FlagEntry{contracts.Flag("rename", Message(MsgTickRename))},
	})
	if err != nil {
		return nil, err
	}

	group, err := contracts.Remote(ContractGroup, contracts.RemoteDeclaration{
		Version:     1,
		Params:      contracts.Params{contracts.Prop("group", contracts.Str())},
		HostAddress: serverHostAddress,
		State: []contracts.RemoteStateEntry{
			contracts.StateEntry("info", contracts.Obj(
				contracts.Prop("group", contracts.Str()),
				contracts.Prop("name", contracts.Str()),
			)),
		},
		Methods: []contracts.RemoteMethodEntry{
			contracts.Meth("addMember", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("person", contracts.Str())), contracts.Nul()))),
			contracts.Meth("removeMember", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("person", contracts.Str())), contracts.Nul()))),
		},
		Flags: []contracts.FlagEntry{contracts.Flag("change", Message(MsgTickChange))},
	})
	if err != nil {
		return nil, err
	}

	ws, err := contracts.Remote(ContractWorkspace, contracts.RemoteDeclaration{
		Version:     2,
		Params:      contracts.Params{contracts.Prop("workspace", contracts.Str())},
		HostAddress: serverHostAddress,
		State: []contracts.RemoteStateEntry{
			contracts.StateEntry("info", contracts.Obj(
				contracts.Prop("present", contracts.Bool()),
				contracts.Prop("workspace", contracts.Str()),
				contracts.Prop("name", contracts.Str()),
				contracts.Prop("kind", contracts.Str()),
				contracts.Prop("parent", contracts.Str()),
			)),
			contracts.StateEntry("makes", contracts.NewGrantable(contracts.Arr(contracts.Str()))),
		},
		Methods: []contracts.RemoteMethodEntry{
			contracts.Meth("makeThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("kind", contracts.Str()), contracts.Prop("name", contracts.Str())), contracts.Obj(contracts.Prop("thing", contracts.Str()))))),
			contracts.Meth("makeWorkspace", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("kind", contracts.Str()), contracts.Prop("name", contracts.Str())), contracts.Obj(contracts.Prop("workspace", contracts.Str()))))),
			contracts.Meth("linkThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str())), contracts.Nul()))),
			contracts.Meth("unlinkThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str())), contracts.Obj(contracts.Prop("kind", contracts.OneOf("removed", "deleted")))))),
			contracts.Meth("moveThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str()), contracts.Prop("from", contracts.Str())), contracts.Nul()))),
			contracts.Meth("archiveWorkspace", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("workspace", contracts.Str()), contracts.Prop("archived", contracts.Bool())), contracts.Obj(contracts.Prop("archived", contracts.Bool()))))),
			contracts.Meth("removeWorkspace", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("workspace", contracts.Str())), contracts.Nul()))),
			contracts.Meth("moveWorkspace", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("workspace", contracts.Str()), contracts.Prop("to", contracts.Str())), contracts.Obj(contracts.Prop("members", contracts.Int()), contracts.Prop("ticks", contracts.Int()), contracts.Prop("invites", contracts.Int()))))),
			contracts.Meth("hideThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str()), contracts.Prop("shown", contracts.Bool())), contracts.Nul()))),
			contracts.Meth("setShowsThings", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("shown", contracts.Bool())), contracts.Nul()))),
			contracts.Meth("renameThing", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str()), contracts.Prop("name", contracts.Str())), contracts.Nul()))),
			contracts.Meth("setView", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str()), contracts.Prop("view", contracts.Str())), contracts.Nul()))),
			contracts.Meth("renameWorkspace", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("workspace", contracts.Str()), contracts.Prop("name", contracts.Str())), contracts.Nul()))),
			contracts.Meth("setWorkspaceView", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("workspace", contracts.Str()), contracts.Prop("view", contracts.Str())), contracts.Nul()))),
			contracts.Meth("putIn", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("partyKey", contracts.Str())), contracts.Nul()))),
			contracts.Meth("takeOut", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("partyKey", contracts.Str())), contracts.Nul()))),
			contracts.Meth("hideParty", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("partyKey", contracts.Str()), contracts.Prop("shown", contracts.Bool())), contracts.Nul()))),
			contracts.Meth("setShowsPeople", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("shown", contracts.Bool())), contracts.Nul()))),
			contracts.Meth("makeGroup", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("name", contracts.Str())), contracts.Str()))),
			contracts.Meth("invite", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("role", contracts.OneOf("member", "guest"))), contracts.Obj(contracts.Prop("url", contracts.Str()))))),
			contracts.Meth("setTick", contracts.NewGrantable(contracts.NewMethod(contracts.Obj(contracts.Prop("thing", contracts.Str()), contracts.Prop("tick", contracts.Str())), contracts.Nul()))),
			contracts.Meth("putGuestsBack", contracts.NewGrantable(contracts.NewMethod(contracts.Nul(), contracts.Nul()))),
		},
		Flags: []contracts.FlagEntry{
			contracts.Flag(TickPresent, Message(MsgTickPresent)),
			contracts.Flag(TickMake, Message(MsgTickMake)),
			contracts.Flag(TickLink, Message(MsgTickLink)),
			contracts.Flag(TickHide, Message(MsgTickHide)),
			contracts.Flag(TickRename, Message(MsgTickRename)),
			contracts.Flag(TickManagePeople, Message(MsgTickManagePeople)),
			contracts.Flag(TickManageTicks, Message(MsgTickManageTicks)),
		},
	})
	if err != nil {
		return nil, err
	}

	return &RemoteContracts{
		DefaultApp: defaultApp,
		Me:         me,
		MyMarks:    myMarks,
		Person:     person,
		Group:      group,
		Workspace:  ws,
	}, nil
}
