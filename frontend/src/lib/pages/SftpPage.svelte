<script lang="ts">
  import { tick } from "svelte";
  import { app } from "../stores/app.svelte";
  import { tabs } from "../stores/tabs.svelte";
  import { sftp } from "../stores/sftp.svelte";
  import {
    crumbs,
    dateLabel,
    isSensitive,
    sizeLabel,
  } from "../files";
  import type { FileEntry } from "../types";
  import Icon from "../components/Icon.svelte";
  import OsBadge from "../components/OsBadge.svelte";
  import SftpDetails from "../components/SftpDetails.svelte";
  import SftpTransfers from "../components/SftpTransfers.svelte";
  import SftpDialogs from "../components/SftpDialogs.svelte";

  let hostMenu = $state(false);
  let uploadMenu = $state(false);
  let rowMenu = $state<{ x: number; y: number } | null>(null);
  let listEl = $state<HTMLElement>();
  let crumbEl = $state<HTMLElement>();

  const crumbList = $derived(crumbs(sftp.cwd));
  const folderName = $derived(
    crumbList.length ? crumbList[crumbList.length - 1].name : "/",
  );
  const usedPct = $derived(
    sftp.usage && sftp.usage.total > 0
      ? Math.min(
          100,
          Math.max(
            2,
            ((sftp.usage.total - sftp.usage.free) / sftp.usage.total) * 100,
          ),
        )
      : 0,
  );
  const chipLabel = $derived(
    sftp.status === "connected"
      ? "Connected to"
      : sftp.status === "connecting"
        ? "Connecting to"
        : sftp.status === "closed"
          ? "Disconnected from"
          : "Not connected",
  );

  function closeMenus() {
    hostMenu = false;
    uploadMenu = false;
    rowMenu = null;
  }

  function pickHost(id: string) {
    closeMenus();
    void sftp.connectById(id);
  }

  function openTerminal() {
    if (sftp.host) tabs.open(sftp.host);
  }

  // After moving to another folder, keep keyboard focus on the list.
  $effect(() => {
    void sftp.cwd;
    tick().then(() => listEl?.focus({ preventScroll: true }));
  });

  // Keep the breadcrumb scrolled to the folder we are in.
  $effect(() => {
    void sftp.cwd;
    tick().then(() => {
      if (crumbEl) crumbEl.scrollLeft = crumbEl.scrollWidth;
    });
  });

  // Keep the keyboard cursor on screen.
  $effect(() => {
    const p = sftp.cursor;
    if (!p || !listEl) return;
    listEl
      .querySelector<HTMLElement>(`[data-path="${CSS.escape(p)}"]`)
      ?.scrollIntoView({ block: "nearest" });
  });

  function onRowClick(e: MouseEvent, entry: FileEntry) {
    sftp.select(entry, { ctrl: e.ctrlKey || e.metaKey, shift: e.shiftKey });
  }

  function openRowMenu(x: number, y: number) {
    uploadMenu = false;
    hostMenu = false;
    rowMenu = {
      x: Math.max(8, Math.min(x, window.innerWidth - 210)),
      y: Math.max(8, Math.min(y, window.innerHeight - 280)),
    };
  }

  function onContext(e: MouseEvent, entry: FileEntry) {
    e.preventDefault();
    if (!sftp.selected.includes(entry.path)) {
      sftp.select(entry, { ctrl: false, shift: false });
    }
    openRowMenu(e.clientX, e.clientY);
  }

  function onDots(e: MouseEvent, entry: FileEntry) {
    e.stopPropagation();
    if (!sftp.selected.includes(entry.path)) {
      sftp.select(entry, { ctrl: false, shift: false });
    }
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    openRowMenu(r.right - 190, r.bottom + 4);
  }

  function onListKey(e: KeyboardEvent) {
    const mod = e.ctrlKey || e.metaKey;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      sftp.step(1, e.shiftKey);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      sftp.step(-1, e.shiftKey);
    } else if (e.key === "Enter") {
      const cur = sftp.current;
      if (cur) {
        e.preventDefault();
        void sftp.open(cur);
      }
    } else if (e.key === "Backspace" || (e.altKey && e.key === "ArrowUp")) {
      e.preventDefault();
      void sftp.up();
    } else if (e.altKey && e.key === "ArrowLeft") {
      e.preventDefault();
      void sftp.goBack();
    } else if (e.key === "Delete") {
      e.preventDefault();
      sftp.askRemove(sftp.selectedEntries);
    } else if (e.key === "F2") {
      const cur = sftp.current;
      if (cur) {
        e.preventDefault();
        sftp.openDialog({ kind: "rename", entry: cur });
      }
    } else if (mod && e.key.toLowerCase() === "a") {
      e.preventDefault();
      sftp.selectAll();
    } else if (e.key === "Escape") {
      sftp.clearSelection();
    }
  }

  function sortMark(key: "name" | "size" | "modTime") {
    return sftp.sortKey === key ? (sftp.sortDir === 1 ? "up" : "down") : null;
  }
</script>

<svelte:window
  onmousedown={closeMenus}
  onkeydown={(e) => e.key === "Escape" && closeMenus()}
/>

<div class="page-wrap">
  <header>
    <div class="titles">
      <p class="eyebrow">Secure file transfer</p>
      <h1 class="page-title">SFTP</h1>
      <p class="page-subtitle">
        Browse and manage remote files over your encrypted connection.
      </p>
    </div>

    <div class="actions">
      <div class="menu-anchor">
        <button
          class="chip"
          class:open={hostMenu}
          onmousedown={(e) => e.stopPropagation()}
          onclick={() => {
            rowMenu = null;
            uploadMenu = false;
            hostMenu = !hostMenu;
          }}
          aria-haspopup="menu"
          aria-expanded={hostMenu}
        >
          <span class="chip-icon"><Icon name="server" size={16} /></span>
          <span class="chip-text">
            <small>{chipLabel}</small>
            <strong>{sftp.host?.name ?? "Choose a host"}</strong>
          </span>
          <i
            class="dot {sftp.status}"
            title={sftp.status === "connected" ? "SFTP connected" : ""}
          ></i>
          <Icon name="chevron" size={14} />
        </button>

        {#if hostMenu}
          <div
            class="menu hostmenu"
            role="menu"
            tabindex="-1"
            onmousedown={(e) => e.stopPropagation()}
          >
            <div class="menu-head">
              <span>Browse files on</span>
              <small>{app.hosts.length} host{app.hosts.length === 1 ? "" : "s"}</small>
            </div>
            {#if app.hosts.length === 0}
              <p class="menu-empty">No hosts yet.</p>
              <button
                class="menu-item"
                role="menuitem"
                onclick={() => {
                  closeMenus();
                  app.go("hosts");
                }}
              >
                <Icon name="plus" size={15} /> Add a host
              </button>
            {:else}
              {#each app.hosts as h (h.id)}
                <button
                  class="menu-item host"
                  role="menuitem"
                  onclick={() => pickHost(h.id)}
                >
                  <OsBadge os={h.os} like={h.osLike} size={20} />
                  <span class="host-text">
                    <strong>{h.name}</strong>
                    <small>{h.user}@{h.address}</small>
                  </span>
                  {#if sftp.host?.id === h.id && sftp.status === "connected"}
                    <span class="tick"><Icon name="check" size={14} /></span>
                  {/if}
                </button>
              {/each}
            {/if}
          </div>
        {/if}
      </div>

      <button
        class="btn"
        onclick={openTerminal}
        disabled={!sftp.host || sftp.status === "connecting"}
      >
        <Icon name="terminal" size={15} /> Open terminal
      </button>
    </div>
  </header>

  <section class="card">
    {#if sftp.status === "connected" || (sftp.status === "closed" && sftp.entries.length > 0)}
      <div class="toolbar">
        <div class="nav">
          <button
            class="sq"
            onclick={() => sftp.goBack()}
            disabled={sftp.history.length === 0 || !sftp.connected}
            aria-label="Back"
            title="Back (Alt+Left)"
          >
            <Icon name="arrowLeft" size={15} />
          </button>
          <button
            class="sq"
            onclick={() => sftp.goHome()}
            disabled={!sftp.connected}
            aria-label="Home folder"
            title="Home folder"
          >
            <Icon name="home" size={15} />
          </button>
        </div>

        <div class="path" bind:this={crumbEl} aria-label="Current folder">
          <button class="crumb root" onclick={() => sftp.navigate("/")} disabled={!sftp.connected}>/</button>
          {#each crumbList as c, i (c.path)}
            {#if i > 0}<span class="sep"><Icon name="chevron" size={11} /></span>{/if}
            {#if i === 0}<span class="sep"></span>{/if}
            <button
              class="crumb"
              class:last={i === crumbList.length - 1}
              onclick={() => sftp.navigate(c.path)}
              disabled={!sftp.connected}
            >{c.name}</button>
          {/each}
        </div>

        <button
          class="sq"
          onclick={() => sftp.refresh()}
          disabled={!sftp.connected}
          aria-label="Refresh"
          title="Refresh"
        >
          <span class:spin={sftp.loading}><Icon name="refresh" size={15} /></span>
        </button>

        <div class="grow"></div>

        <label class="filter">
          <Icon name="search" size={14} />
          <input
            placeholder="Filter files"
            bind:value={sftp.filter}
            aria-label="Filter files"
            disabled={!sftp.connected}
          />
        </label>
        <button
          class="btn"
          onclick={() => sftp.openDialog({ kind: "mkdir" })}
          disabled={!sftp.connected}
        >
          <Icon name="folderPlus" size={15} /> New folder
        </button>

        <div class="menu-anchor">
          <button
            class="btn btn-primary"
            disabled={!sftp.connected}
            onmousedown={(e) => e.stopPropagation()}
            onclick={() => {
              rowMenu = null;
              hostMenu = false;
              uploadMenu = !uploadMenu;
            }}
            aria-haspopup="menu"
            aria-expanded={uploadMenu}
          >
            <Icon name="upload" size={15} /> Upload
          </button>
          {#if uploadMenu}
            <div
              class="menu right"
              role="menu"
              tabindex="-1"
              onmousedown={(e) => e.stopPropagation()}
            >
              <button
                class="menu-item"
                role="menuitem"
                onclick={() => {
                  closeMenus();
                  void sftp.pickAndUpload(false);
                }}
              >
                <Icon name="file" size={15} /> Upload files…
              </button>
              <button
                class="menu-item"
                role="menuitem"
                onclick={() => {
                  closeMenus();
                  void sftp.pickAndUpload(true);
                }}
              >
                <Icon name="folder" size={15} /> Upload a folder…
              </button>
            </div>
          {/if}
        </div>
      </div>

      {#if sftp.status === "closed"}
        <div class="banner">
          <Icon name="alert" size={15} />
          <span>{sftp.error}</span>
          <button class="btn" onclick={() => sftp.reconnect()}>Reconnect</button>
        </div>
      {/if}

      <div class="subhead">
        <strong>{folderName}</strong>
        <small>{sftp.entries.length} item{sftp.entries.length === 1 ? "" : "s"}</small>
        <span class="state {sftp.status === 'closed' ? 'bad' : 'ok'}">
          <i></i>{sftp.status === "closed"
            ? "Disconnected"
            : sftp.loading
              ? "Loading…"
              : "SFTP connected"}
        </span>
      </div>

      <div class="body">
        <div class="files">
          <div class="cols head" role="row">
            <button class="th" onclick={() => sftp.setSort("name")}>
              Name
              {#if sortMark("name")}<Icon name={sortMark("name")!} size={11} />{/if}
            </button>
            <button class="th" onclick={() => sftp.setSort("size")}>
              Size
              {#if sortMark("size")}<Icon name={sortMark("size")!} size={11} />{/if}
            </button>
            <button class="th" onclick={() => sftp.setSort("modTime")}>
              Modified
              {#if sortMark("modTime")}<Icon name={sortMark("modTime")!} size={11} />{/if}
            </button>
            <span class="th static">Permissions</span>
            <span></span>
          </div>

          <div
            class="list"
            role="listbox"
            aria-multiselectable="true"
            aria-label="Files in {sftp.cwd}"
            tabindex="0"
            bind:this={listEl}
            onkeydown={onListKey}
          >
            {#each sftp.view as e (e.path)}
              {@const on = sftp.selected.includes(e.path)}
              <!-- keyboard use is handled once, on the list itself (arrows, Enter, Delete) -->
              <!-- svelte-ignore a11y_click_events_have_key_events -->
              <div
                class="cols row"
                class:on
                class:cur={sftp.cursor === e.path}
                role="option"
                aria-selected={on}
                tabindex="-1"
                data-path={e.path}
                onclick={(ev) => onRowClick(ev, e)}
                ondblclick={() => sftp.open(e)}
                oncontextmenu={(ev) => onContext(ev, e)}
              >
                <span class="name">
                  <span
                    class="ficon"
                    class:dir={e.isDir}
                    class:warn={!e.isDir && isSensitive(e.name)}
                  >
                    <Icon name={e.isDir ? "folder" : "file"} size={16} />
                  </span>
                  <span class="label">
                    <span class="text selectable">{e.name}</span>
                    {#if e.isDir}<em>Double-click to open</em>{/if}
                  </span>
                  {#if e.isSymlink}<span class="tag">link</span>{/if}
                </span>
                <span class="mono dim">{e.isDir ? "—" : sizeLabel(e.size)}</span>
                <span class="mono dim">{dateLabel(e.modTime)}</span>
                <span class="mono faint">{e.mode}</span>
                <button
                  class="icon-btn dots"
                  aria-label="More actions for {e.name}"
                  onmousedown={(ev) => ev.stopPropagation()}
                  onclick={(ev) => onDots(ev, e)}
                >
                  <Icon name="dots" size={16} />
                </button>
              </div>
            {:else}
              <p class="none">
                {#if sftp.loading}
                  Loading…
                {:else if sftp.filter.trim()}
                  No files match “{sftp.filter.trim()}”.
                {:else}
                  This folder is empty.
                {/if}
              </p>
            {/each}
          </div>
        </div>

        <SftpDetails />
      </div>

      <div class="foot">
        <span>
          {sftp.view.length === sftp.entries.length
            ? `${sftp.entries.length} item${sftp.entries.length === 1 ? "" : "s"}`
            : `${sftp.view.length} of ${sftp.entries.length} items`}
        </span>
        {#if sftp.usage && sftp.usage.total > 0}
          <span>
            {sizeLabel(sftp.usage.total - sftp.usage.free)} used of {sizeLabel(
              sftp.usage.total,
            )}
          </span>
          <span class="bar"><i style:width="{usedPct}%"></i></span>
        {/if}
      </div>
    {:else}
      <div class="stage">
        {#if sftp.status === "connecting"}
          <span class="spinner"></span>
          <h2>Connecting to {sftp.host?.name}…</h2>
          <p>
            If this server is new to you, you will be asked to check its
            fingerprint first.
          </p>
        {:else if sftp.status === "closed"}
          <span class="big warn"><Icon name="alert" size={24} /></span>
          <h2>Connection lost</h2>
          <p>{sftp.error}</p>
          <button class="btn btn-primary" onclick={() => sftp.reconnect()}>
            Reconnect
          </button>
        {:else}
          <span class="big"><Icon name="folder" size={24} /></span>
          <h2>Choose a host</h2>
          <p>Pick a server to browse its files and transfer them securely.</p>
          {#if sftp.error}<p class="error-text selectable">{sftp.error}</p>{/if}

          {#if app.hosts.length === 0}
            <button class="btn btn-primary" onclick={() => app.go("hosts")}>
              <Icon name="plus" size={15} /> Add a host
            </button>
          {:else}
            <div class="hostgrid">
              {#each app.hosts as h (h.id)}
                <button class="hostcard" onclick={() => pickHost(h.id)}>
                  <OsBadge os={h.os} like={h.osLike} size={30} />
                  <span class="host-text">
                    <strong>{h.name}</strong>
                    <small>{h.user}@{h.address}</small>
                  </span>
                </button>
              {/each}
            </div>
          {/if}
        {/if}
      </div>
    {/if}

    <SftpTransfers />
  </section>
</div>

{#if rowMenu}
  {@const sel = sftp.selectedEntries}
  {@const one = sftp.current}
  <div
    class="menu floating"
    role="menu"
    tabindex="-1"
    style:left="{rowMenu.x}px"
    style:top="{rowMenu.y}px"
    onmousedown={(e) => e.stopPropagation()}
  >
    {#if one?.isDir}
      <button
        class="menu-item"
        role="menuitem"
        onclick={() => {
          closeMenus();
          void sftp.open(one);
        }}
      >
        <Icon name="folder" size={15} /> Open
      </button>
    {/if}
    <button
      class="menu-item"
      role="menuitem"
      onclick={() => {
        closeMenus();
        void sftp.download(sel);
      }}
    >
      <Icon name="download" size={15} />
      {sel.length > 1 ? `Download ${sel.length} items` : "Download"}
    </button>
    {#if one}
      <button
        class="menu-item"
        role="menuitem"
        onclick={() => {
          closeMenus();
          sftp.openDialog({ kind: "rename", entry: one });
        }}
      >
        <Icon name="pencil" size={15} /> Rename
      </button>
      <button
        class="menu-item"
        role="menuitem"
        onclick={() => {
          closeMenus();
          sftp.openDialog({ kind: "chmod", entry: one });
        }}
      >
        <Icon name="lock" size={15} /> Permissions…
      </button>
      <button
        class="menu-item"
        role="menuitem"
        onclick={() => {
          closeMenus();
          void sftp.copyPath(one);
        }}
      >
        <Icon name="copy" size={15} /> Copy path
      </button>
    {/if}
    <div class="menu-sep"></div>
    <button
      class="menu-item danger"
      role="menuitem"
      onclick={() => {
        closeMenus();
        sftp.askRemove(sel);
      }}
    >
      <Icon name="trash" size={15} />
      {sel.length > 1 ? `Delete ${sel.length} items` : "Delete"}
    </button>
  </div>
{/if}

<SftpDialogs />

<style>
  .page-wrap {
    display: flex;
    flex-direction: column;
    gap: 22px;
    height: 100%;
    min-height: 520px;
    padding: 30px 32px 24px;
  }
  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 20px;
  }
  .eyebrow {
    margin-bottom: 4px;
  }
  .page-subtitle {
    margin-top: 7px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  /* ---- host chip ---- */
  .menu-anchor {
    position: relative;
  }
  .chip {
    display: flex;
    align-items: center;
    gap: 11px;
    height: 42px;
    padding: 0 13px 0 8px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--card);
    color: var(--text-dim);
    transition: border-color 0.15s, background 0.15s;
  }
  .chip:hover,
  .chip.open {
    border-color: var(--accent-border);
    background: var(--surface);
  }
  .chip-icon {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 8px;
    color: var(--accent-text);
    background: var(--accent-soft);
  }
  .chip-text {
    display: grid;
    text-align: left;
    line-height: 1.2;
    min-width: 96px;
  }
  .chip-text small {
    font-size: 10px;
    color: var(--text-faint);
  }
  .chip-text strong {
    font-size: 13px;
    font-weight: 600;
    color: var(--text-strong);
  }
  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--text-faint);
  }
  .dot.connected {
    background: var(--success);
    box-shadow: 0 0 8px rgba(75, 209, 155, 0.6);
  }
  .dot.connecting {
    background: var(--warning);
  }
  .dot.closed {
    background: var(--danger);
  }

  /* ---- menus ---- */
  .menu {
    position: absolute;
    z-index: 300;
    top: calc(100% + 8px);
    min-width: 190px;
    padding: 6px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface-2);
    box-shadow: var(--shadow);
    animation: pop 0.14s ease;
  }
  .menu.right {
    right: 0;
  }
  .menu.hostmenu {
    right: 0;
    width: 290px;
    max-height: 340px;
    overflow-y: auto;
  }
  .menu.floating {
    position: fixed;
    top: 0;
    z-index: 600;
    width: 200px;
  }
  .menu-head {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    padding: 6px 8px 8px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--text-faint);
  }
  .menu-head small {
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
  }
  .menu-empty {
    padding: 6px 8px 10px;
    font-size: 12px;
    color: var(--text-faint);
  }
  .menu-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 8px 9px;
    border: none;
    border-radius: 7px;
    background: none;
    color: var(--text);
    font-size: 13px;
    text-align: left;
  }
  .menu-item:hover {
    background: var(--surface-3);
  }
  .menu-item.danger {
    color: var(--danger);
  }
  .menu-item.danger:hover {
    background: var(--danger-soft);
  }
  .menu-sep {
    height: 1px;
    margin: 5px 4px;
    background: var(--border);
  }
  .host-text {
    display: grid;
    min-width: 0;
    flex: 1;
    line-height: 1.25;
  }
  .host-text strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-strong);
  }
  .host-text small {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 11px var(--font-mono);
    color: var(--text-faint);
  }
  .tick {
    color: var(--accent-text);
  }

  /* ---- the card ---- */
  .card {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--card);
    overflow: hidden;
  }

  .toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
  }
  .nav {
    display: flex;
    gap: 6px;
  }
  .grow {
    flex: 1;
  }
  .sq {
    display: grid;
    place-items: center;
    flex: none;
    width: 34px;
    height: 34px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text-dim);
    transition: background 0.12s, color 0.12s;
  }
  .sq:hover:not(:disabled) {
    background: var(--surface-3);
    color: var(--text-strong);
  }
  .sq:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .spin {
    display: inline-grid;
    animation: spin 0.9s linear infinite;
  }

  .path {
    display: flex;
    align-items: center;
    flex: 0 1 380px;
    min-width: 120px;
    height: 34px;
    padding: 0 6px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--input-bg);
    overflow-x: auto;
    scrollbar-width: none;
    white-space: nowrap;
  }
  .path::-webkit-scrollbar {
    display: none;
  }
  .crumb {
    flex: none;
    padding: 3px 6px;
    border: none;
    border-radius: 5px;
    background: none;
    font: 11.5px var(--font-mono);
    color: var(--text-dim);
  }
  .crumb:hover:not(:disabled) {
    background: var(--surface-3);
    color: var(--text-strong);
  }
  .crumb.last {
    color: var(--text-strong);
    font-weight: 600;
  }
  .crumb.root {
    padding: 3px 5px;
    color: var(--text-faint);
  }
  .sep {
    display: inline-flex;
    flex: none;
    color: var(--text-faint);
  }

  .filter {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 170px;
    height: 36px;
    padding: 0 11px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--input-bg);
    color: var(--text-faint);
  }
  .filter:focus-within {
    border-color: var(--accent-border);
    box-shadow: 0 0 0 3px var(--accent-soft);
  }
  .filter input {
    width: 100%;
    min-width: 0;
    border: none;
    outline: none;
    background: none;
    color: var(--text);
    font: inherit;
    font-size: 12.5px;
    user-select: text;
  }
  .filter input::placeholder {
    color: var(--text-faint);
  }

  .banner {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 14px;
    border-bottom: 1px solid var(--border);
    background: var(--danger-soft);
    color: var(--danger);
    font-size: 13px;
  }
  .banner span {
    flex: 1;
  }
  .banner .btn {
    height: 30px;
  }

  .subhead {
    display: flex;
    align-items: baseline;
    gap: 9px;
    padding: 12px 18px 10px;
    border-bottom: 1px solid var(--border);
  }
  .subhead strong {
    font-size: 14px;
    font-weight: 600;
    color: var(--text-strong);
  }
  .subhead small {
    font-size: 10.5px;
    color: var(--text-faint);
  }
  .state {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
    font-size: 11px;
  }
  .state i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
  }
  .state.ok {
    color: var(--accent-text);
  }
  .state.ok i {
    background: var(--success);
    box-shadow: 0 0 8px rgba(75, 209, 155, 0.45);
  }
  .state.bad {
    color: var(--danger);
  }
  .state.bad i {
    background: var(--danger);
  }

  /* ---- file list ---- */
  .body {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 280px;
    flex: 1;
    min-height: 0;
  }
  .files {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 92px 140px 116px 38px;
    align-items: center;
    gap: 10px;
    padding: 0 12px 0 18px;
  }
  .cols.head {
    height: 34px;
    border-bottom: 1px solid var(--border);
  }
  .th {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 0;
    border: none;
    background: none;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--text-faint);
    text-align: left;
  }
  .th:hover:not(.static) {
    color: var(--text);
  }
  .th.static {
    cursor: default;
  }
  .list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    outline: none;
  }
  .row {
    position: relative;
    height: 47px;
    border-bottom: 1px solid color-mix(in srgb, var(--border) 55%, transparent);
    cursor: default;
    transition: background 0.1s;
  }
  .row:hover {
    background: var(--surface);
  }
  .row.on {
    background: var(--accent-soft);
  }
  .row.on::before {
    content: "";
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 2px;
    background: var(--accent-line);
  }
  .list:focus-visible .row.cur {
    outline: 1px solid var(--accent-border);
    outline-offset: -1px;
  }
  .name {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .ficon {
    display: grid;
    place-items: center;
    flex: none;
    width: 28px;
    height: 28px;
    border-radius: 8px;
    color: var(--text-dim);
    background: var(--surface-2);
    border: 1px solid var(--border);
  }
  .ficon.dir {
    color: var(--accent-text);
    background: var(--accent-soft);
    border-color: var(--accent-border);
  }
  .ficon.warn {
    color: var(--warning);
    background: rgba(251, 191, 36, 0.1);
    border-color: rgba(251, 191, 36, 0.3);
  }
  .label {
    display: grid;
    min-width: 0;
    line-height: 1.25;
  }
  .label .text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 13px;
    color: var(--text-strong);
  }
  .label em {
    font-style: normal;
    font-size: 10px;
    color: var(--text-faint);
  }
  .tag {
    flex: none;
    padding: 1px 6px;
    border-radius: 99px;
    font-size: 10px;
    color: var(--text-dim);
    background: var(--surface-3);
  }
  .mono {
    font: 11.5px var(--font-mono);
    white-space: nowrap;
  }
  .dim {
    color: var(--text-dim);
  }
  .faint {
    color: var(--text-faint);
  }
  .dots {
    opacity: 0;
  }
  .row:hover .dots,
  .row.on .dots,
  .dots:focus-visible {
    opacity: 1;
  }
  .none {
    padding: 40px 18px;
    text-align: center;
    font-size: 13px;
    color: var(--text-faint);
  }

  .foot {
    display: flex;
    align-items: center;
    gap: 16px;
    height: 34px;
    padding: 0 18px;
    border-top: 1px solid var(--border);
    font: 10.5px var(--font-mono);
    color: var(--text-faint);
  }
  .bar {
    width: 84px;
    height: 4px;
    border-radius: 4px;
    background: var(--surface-3);
    overflow: hidden;
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 4px;
    background: var(--accent-line);
  }

  /* ---- not connected ---- */
  .stage {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 10px;
    padding: 30px;
    text-align: center;
    min-height: 0;
    overflow-y: auto;
  }
  .stage h2 {
    font-size: 19px;
    font-weight: 600;
    letter-spacing: -0.03em;
    color: var(--text-strong);
  }
  .stage p {
    max-width: 420px;
    font-size: 13px;
    color: var(--text-dim);
  }
  .big {
    display: grid;
    place-items: center;
    width: 52px;
    height: 52px;
    border-radius: 15px;
    color: var(--accent-text);
    background: var(--accent-soft);
    border: 1px solid var(--accent-border);
  }
  .big.warn {
    color: var(--warning);
    background: rgba(251, 191, 36, 0.1);
    border-color: rgba(251, 191, 36, 0.3);
  }
  .spinner {
    width: 26px;
    height: 26px;
    border: 2px solid var(--border-strong);
    border-top-color: var(--accent-line);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }
  .hostgrid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
    gap: 10px;
    width: min(760px, 100%);
    margin-top: 12px;
  }
  .hostcard {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    text-align: left;
    transition: border-color 0.15s, background 0.15s;
  }
  .hostcard:hover {
    border-color: var(--accent-border);
    background: var(--surface-2);
  }

  @keyframes pop {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
  }
</style>