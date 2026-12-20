// Pure TypeScript panel wiring for @piggy/gui-things (zero @piggy/app/v1/web import so tests run standalone).
import {
  type LinkRow,
  type ManagedRow,
  type Offer,
  type PiGroupRow,
  type PiLinkRow,
  type PiPersonRow,
  type ShareRow,
  el,
  makeErrorLine,
  setErrorLine,
} from "./types.ts";
import { RowHeading, RowList, RowNote, ValueRow } from "./rows.ts";
import { TitleRow, WorkspaceTitle } from "./title-row.ts";
import { openPickSheet, PickerShell } from "./picker-shell.ts";
import { PrivateChoice, PrivateSwitch, WhyDisclosure } from "./privacy-share.ts";
import { LinkRowView, OffersHold, openLinkSheet, openThingRowSheet } from "./sheets-and-links.ts";
import { AllGroupsRow, AllLinksRow, AllPeopleRow, PersonRow } from "./people.ts";
import { AppCannotShowView, HostedViewPart, SettingsUp } from "./boundaries.ts";

export interface ThingsShellLike {
  pluginAssetUrl(pluginName: string, assetPath: string): string;
  apiFetch<T = any>(path: string, opts?: RequestInit): Promise<T>;
}

export function ensureStylesheet(shell: ThingsShellLike): void {
  if (typeof document === "undefined" || !document.head) return;
  const existing = document.querySelector('link[data-piggy-gui-things-css="true"]');
  if (existing) return;
  const link = document.createElement("link");
  link.setAttribute("rel", "stylesheet");
  link.setAttribute("data-piggy-gui-things-css", "true");
  link.setAttribute("href", shell.pluginAssetUrl("@piggy/gui-things", "styles.css"));
  document.head.appendChild(link);
}

interface ThingsWorkspaceSnapshot {
  workspace: string;
  name: string;
  parent?: string | null;
  parentName?: string | null;
  showsThings: boolean;
  isPrivate: boolean;
  canManage: boolean;
  canHide: boolean;
  canRename: boolean;
  here: ManagedRow[];
  above: ManagedRow[];
  shareRows: ShareRow[];
  links: LinkRow[];
  people: PiPersonRow[];
  groups: PiGroupRow[];
  piLinks: PiLinkRow[];
  offers: Offer[];
}

function normalizeManagedRows(raw: any[], fromFallback: string | null): ManagedRow[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((r) => ({
    thing: String(r.thing ?? r.id ?? ""),
    kind: String(r.kind ?? "thing"),
    name: String(r.name ?? r.title ?? r.id ?? "Untitled"),
    from: r.from !== undefined ? (r.from === null ? null : String(r.from)) : fromFallback,
    fixed: Boolean(r.fixed),
    hidden: Boolean(r.hidden),
    letIn: r.letIn !== undefined ? Boolean(r.letIn) : true,
    override: Boolean(r.override),
  }));
}

async function fetchWorkspaceSnapshot(shell: ThingsShellLike, workspaceId = ""): Promise<ThingsWorkspaceSnapshot> {
  const qs = workspaceId ? `?workspace=${encodeURIComponent(workspaceId)}` : "";
  const rethrowAuthOrMissing = (err: unknown): never => {
    throw err;
  };
  const optionalFetch = async (path: string): Promise<any> => {
    try {
      return await shell.apiFetch<any>(path);
    } catch (err: any) {
      const status = typeof err?.status === "number" ? err.status : 0;
      if (status === 401 || status === 403) return rethrowAuthOrMissing(err);
      return {};
    }
  };
  const [managed, whoMay, peopleSnap, groupsSnap, invitesSnap] = await Promise.all([
    shell.apiFetch<any>(`/api/things/managed${qs}`),
    optionalFetch(`/api/things/who-may${qs}`),
    optionalFetch(`/api/things/people${qs}`),
    optionalFetch(`/api/things/groups${qs}`),
    optionalFetch(`/api/things/invites${qs}`),
  ]);

  const ws = String(managed?.workspace ?? peopleSnap?.workspace ?? workspaceId ?? "pi");
  const name = String(managed?.name ?? peopleSnap?.name ?? "This Pi");
  const here = normalizeManagedRows(managed?.here, null);
  const above = normalizeManagedRows(managed?.above, managed?.parent ?? "above");

  const shareRows: ShareRow[] = Array.isArray(whoMay?.rows)
    ? whoMay.rows.map((r: any) => ({
        partyKey: String(r.partyKey ?? r.key ?? r.name ?? ""),
        party: r.party ?? { kind: "person", person: String(r.partyKey ?? r.name ?? "") },
        name: String(r.name ?? r.partyKey ?? "Unknown"),
        role: (r.role ?? "viewer") as ShareRow["role"],
        set: (r.set ?? r.role ?? "viewer") as ShareRow["set"],
        from: r.from ?? null,
        by: r.by ?? { kind: "system", reason: "owner" },
        inherited: Boolean(r.inherited ?? (r.from !== null && r.from !== undefined)),
        isOwner: Boolean(r.owner ?? r.isOwner),
      }))
    : [];

  const linksRaw = Array.isArray(invitesSnap?.invites)
    ? invitesSnap.invites
    : Array.isArray(invitesSnap)
      ? invitesSnap
      : [];
  const links: LinkRow[] = linksRaw.map((inv: any) => ({
    invite: String(inv.id ?? inv.invite ?? ""),
    note: inv.note ? String(inv.note) : undefined,
    target: inv.target?.name ? { name: String(inv.target.name) } : null,
    role: (inv.role ?? "viewer") as LinkRow["role"],
    uses: inv.uses === "unlimited" ? "unlimited" : Number(inv.maxUses ?? inv.uses ?? 1),
    used: Number(inv.used ?? 0),
    expiresAt: Number(inv.expiresAt ?? Date.now() + 86400000),
    by: inv.by ?? { kind: "system", reason: "owner" },
    group: inv.group?.name ? { group: inv.group.group, name: String(inv.group.name) } : null,
    people: Array.isArray(inv.people) ? inv.people : [],
  }));

  const peopleRaw = Array.isArray(peopleSnap?.people)
    ? peopleSnap.people
    : Array.isArray(peopleSnap?.allPeople)
      ? peopleSnap.allPeople
      : [];
  const people: PiPersonRow[] = peopleRaw.map((p: any) => ({
    person: String(p.person ?? p.id ?? ""),
    name: String(p.name ?? p.person ?? p.id ?? "Unknown"),
    owner: Boolean(p.owner),
    roles: Array.isArray(p.roles) ? p.roles : [],
    groups: Array.isArray(p.groups) ? p.groups : [],
  }));

  const groupsRaw = Array.isArray(groupsSnap?.groups)
    ? groupsSnap.groups
    : Array.isArray(groupsSnap)
      ? groupsSnap
      : [];
  const groups: PiGroupRow[] = groupsRaw.map((g: any) => ({
    group: String(g.group ?? g.id ?? ""),
    name: String(g.name ?? g.group ?? "Group"),
    place: String(g.place ?? name),
    managedBy: g.managedBy ?? { kind: "workspace", workspace: ws },
  }));

  const piLinks: PiLinkRow[] = links.map((link) => ({
    invite: link.invite,
    workspace: ws,
    place: name,
    link,
  }));

  const offers: Offer[] = Array.isArray(managed?.offers)
    ? managed.offers.map((o: any) => ({
        kind: String(o.kind ?? "thing"),
        title: String(o.title ?? o.kind ?? "Thing"),
        overriding: Boolean(o.overriding),
      }))
    : [];

  return {
    workspace: ws,
    name,
    parent: managed?.parent ?? null,
    parentName: managed?.parentName ?? null,
    showsThings: managed?.showsThings !== undefined ? Boolean(managed.showsThings) : true,
    isPrivate: Boolean(peopleSnap?.showsPeople === false),
    canManage: Boolean(managed?.canManage ?? true),
    canHide: Boolean(managed?.canHide ?? true),
    canRename: Boolean((managed?.canManage ?? true) && managed?.parent),
    here,
    above,
    shareRows,
    links,
    people,
    groups,
    piLinks,
    offers,
  };
}

export function mountThingsPanel(elRoot: HTMLElement, shell: ThingsShellLike): () => void {
  ensureStylesheet(shell);
  let disposed = false;
  let workspaceId = "";
  let settingsShown = false;
  let makePrivateDraft = false;

  const root = el("div", { className: "pt-root", data: { "data-piggy-gui-things": "" } });
  const errLine = makeErrorLine();
  const body = el("div", { className: "pt-sheet-rows" });
  root.appendChild(errLine);
  root.appendChild(body);
  elRoot.replaceChildren(root);

  const loadAndRender = async () => {
    setErrorLine(errLine);
    try {
      const snap = await fetchWorkspaceSnapshot(shell, workspaceId);
      if (disposed) return;
      renderSnapshot(snap);
    } catch (err) {
      if (disposed) return;
      setErrorLine(errLine, err instanceof Error ? err.message : String(err));
      body.replaceChildren(
        HostedViewPart({
          target: { kind: "workspace", workspace: workspaceId || "pi" },
          view: "things-settings",
          offeredViews: [],
          status: "denied",
        })!
      );
    }
  };

  const renderSnapshot = (snap: ThingsWorkspaceSnapshot) => {
    const sections: Node[] = [];

    const up = SettingsUp({
      to: snap.parent,
      placeName: snap.parentName || "Parent",
      present: Boolean(snap.parent),
      onOpenSettings: (nextWs) => {
        workspaceId = nextWs;
        void loadAndRender();
      },
    });
    if (up) sections.push(up);

    const picker = PickerShell({
      triggerLabel: "+ New",
      title: `New in ${snap.name}`,
      data: { "data-things-new-picker": "" },
      content: (close) => {
        const wrap = el("div", { className: "pt-sheet-rows" });
        wrap.appendChild(
          RowList({
            children: [
              PrivateChoice({
                checked: makePrivateDraft,
                onChange: (next) => {
                  makePrivateDraft = next;
                },
              }),
            ],
          })
        );
        wrap.appendChild(
          OffersHold({
            offers: snap.offers,
            onPick: () => {
              close();
            },
          })
        );
        return wrap;
      },
    });

    sections.push(
      TitleRow({
        mark: "◆",
        title: WorkspaceTitle({
          name: snap.name,
          isRoot: !snap.parent,
          canRename: snap.canRename,
          onRename: async (nextName) => {
            await shell.apiFetch("/api/things/workspaces", {
              method: "PATCH",
              body: JSON.stringify({ parent: snap.parent, workspace: snap.workspace, name: nextName }),
            });
            void loadAndRender();
          },
        }),
        actions: [picker],
        gear: {
          label: `Settings of ${snap.name}`,
          shown: settingsShown,
          onToggle: () => {
            settingsShown = !settingsShown;
            renderSnapshot(snap);
          },
          data: { "data-things-settings-toggle": "" },
        },
      })
    );

    sections.push(RowHeading("Here"));
    if (snap.here.length === 0) {
      sections.push(RowNote({ text: "No things here yet." }));
    } else {
      sections.push(
        RowList({
          data: { "data-things-here": String(snap.here.length) },
          children: snap.here.map((row) =>
            ValueRow({
              icon: row.fixed ? "🔒" : "◆",
              label: row.name,
              value: row.kind,
              data: { "data-things-row": row.thing },
              onChoose: () =>
                openThingRowSheet({
                  row,
                  from: snap.name,
                  canRename: snap.canManage,
                  canMove: snap.canManage && !row.fixed,
                  onRename: async (target, nextName) => {
                    await shell.apiFetch("/api/things/workspaces/thing", {
                      method: "PATCH",
                      body: JSON.stringify({ workspace: snap.workspace, thing: target.thing, name: nextName }),
                    });
                    void loadAndRender();
                  },
                  onDelete: async (target) => {
                    await shell.apiFetch("/api/things/workspaces/unlink-thing", {
                      method: "POST",
                      body: JSON.stringify({ workspace: snap.workspace, thing: target.thing }),
                    });
                    void loadAndRender();
                  },
                  onClose: () => {},
                }),
            })
          ),
        })
      );
    }

    if (snap.above.length > 0) {
      sections.push(RowHeading("Inherited"));
      sections.push(
        RowList({
          data: { "data-things-above": String(snap.above.length) },
          children: snap.above.map((row) =>
            ValueRow({
              icon: "◇",
              label: row.name,
              value: row.hidden ? "Disabled" : row.kind,
              data: { "data-things-row-above": row.thing },
              onChoose: () =>
                openThingRowSheet({
                  row,
                  from: snap.parentName || "above",
                  canHide: snap.canHide,
                  onHide: async (target, shown) => {
                    await shell.apiFetch("/api/things/managed", {
                      method: "PATCH",
                      body: JSON.stringify({ workspace: snap.workspace, thingId: target.thing, shown }),
                    });
                    void loadAndRender();
                  },
                  onClose: () => {},
                }),
            })
          ),
        })
      );
    }

    sections.push(RowHeading("Share & Privacy"));
    const priv = PrivateSwitch({
      isRoot: !snap.parent,
      isPrivate: snap.isPrivate,
      rows: snap.shareRows,
      onSetPrivate: async (next) => {
        await shell.apiFetch("/api/things/people", {
          method: "PATCH",
          body: JSON.stringify({ workspace: snap.workspace, showsPeople: !next }),
        });
        void loadAndRender();
      },
    });
    if (priv) sections.push(priv);

    if (snap.shareRows.length > 0) {
      sections.push(
        RowList({
          children: snap.shareRows.map((sr) =>
            ValueRow({
              label: sr.name,
              value: sr.role,
              data: { "data-things-share-row": sr.partyKey },
              control: WhyDisclosure({ row: sr, placeName: snap.parentName || undefined }),
            })
          ),
        })
      );
    }

    if (snap.links.length > 0) {
      sections.push(RowHeading("Open invite links"));
      sections.push(
        RowList({
          children: snap.links.map((lk) =>
            LinkRowView({
              link: lk,
              onOpen: () =>
                openLinkSheet({
                  link: lk,
                  canRevoke: snap.canManage,
                  onRevoke: async ({ invite }) => {
                    await shell.apiFetch(`/api/things/invites/${encodeURIComponent(invite)}`, { method: "DELETE" });
                    void loadAndRender();
                  },
                  onClose: () => {},
                }),
            })
          ),
        })
      );
    }

    sections.push(RowHeading("This Pi"));
    sections.push(
      RowList({
        children: [
          AllPeopleRow({
            rows: snap.people,
            piWorkspace: snap.workspace,
            canManage: snap.canManage,
            onRemovePerson: async (personId) => {
              await shell.apiFetch("/api/things/people", {
                method: "POST",
                body: JSON.stringify({
                  workspace: snap.workspace,
                  action: "takeOut",
                  party: { kind: "person", person: personId },
                }),
              });
              void loadAndRender();
            },
          }),
          AllGroupsRow({ rows: snap.groups, piWorkspace: snap.workspace }),
          AllLinksRow({ rows: snap.piLinks, canRevoke: snap.canManage }),
        ],
      })
    );

    if (snap.people.length > 0) {
      sections.push(
        RowList({
          children: snap.people.slice(0, 5).map((p) =>
            PersonRow({
              person: p.person,
              name: p.name,
              value: p.owner ? "Owner" : `${p.roles.length} roles`,
              onChoose: () =>
                openPickSheet({
                  title: p.name,
                  data: "person-actions",
                  choices: [
                    { key: "roles", label: `Roles (${p.roles.length})`, current: true },
                    { key: "groups", label: `Groups (${p.groups.length})`, current: false },
                  ],
                  onPick: () => {},
                  onClose: () => {},
                }),
            })
          ),
        })
      );
    }

    if (settingsShown) {
      const cant = AppCannotShowView({
        app: "gui-things",
        appTitle: "Things",
        target: { kind: "workspace", workspace: snap.workspace },
        pathRows: [{ workspace: snap.workspace, kind: "workspace", name: snap.name }],
        defaultUrl: "#things",
        onOpenDefault: () => {
          settingsShown = false;
          renderSnapshot(snap);
        },
      });
      if (cant) sections.push(cant);
    }

    body.replaceChildren(...sections);
  };

  void loadAndRender();
  return () => {
    disposed = true;
  };
}
