<script lang="ts">
  import { sftp } from "../stores/sftp.svelte";
  import { dateLabel, isSensitive, kindLabel, sizeLabel } from "../files";
  import Icon from "./Icon.svelte";

  const e = $derived(sftp.current);
  const many = $derived(sftp.selectedEntries);
  const manySize = $derived(
    many.reduce((n, x) => n + (x.isDir ? 0 : x.size), 0),
  );
</script>

<aside class="details" aria-label="Details">
  <div class="head">
    <span>Details</span>
  </div>

  {#if e}
    <div class="hero">
      <span
        class="big"
        class:dir={e.isDir}
        class:warn={!e.isDir && isSensitive(e.name)}
      >
        <Icon name={e.isDir ? "folder" : "file"} size={26} />
      </span>
      <strong class="selectable" title={e.name}>{e.name}</strong>
      <small>{kindLabel(e)}</small>
    </div>

    <dl>
      <div>
        <dt>Size</dt>
        <dd>{e.isDir ? "—" : sizeLabel(e.size)}</dd>
      </div>
      <div>
        <dt>Modified</dt>
        <dd>{dateLabel(e.modTime)}</dd>
      </div>
      <div>
        <dt>Permissions</dt>
        <dd>{e.mode}</dd>
      </div>
      <div>
        <dt>Owner</dt>
        <dd title="User id : group id (SFTP does not tell us names)">
          {e.uid} : {e.gid}
        </dd>
      </div>
      <div class="path">
        <dt>Path</dt>
        <dd class="selectable">{e.path}</dd>
      </div>
    </dl>

    <div class="buttons">
      <button class="btn dl" onclick={() => sftp.download([e])}>
        <Icon name="download" size={15} /> Download
      </button>
      <button
        class="btn del"
        onclick={() => sftp.askRemove([e])}
        aria-label="Delete {e.name}"
        title="Delete"
      >
        <Icon name="trash" size={15} />
      </button>
    </div>
    <div class="more">
      <button
        class="link"
        onclick={() => sftp.openDialog({ kind: "rename", entry: e })}
      >
        <Icon name="pencil" size={13} /> Rename
      </button>
      <button
        class="link"
        onclick={() => sftp.openDialog({ kind: "chmod", entry: e })}
      >
        <Icon name="lock" size={13} /> Permissions
      </button>
      <button class="link" onclick={() => sftp.copyPath(e)}>
        <Icon name="copy" size={13} /> Copy path
      </button>
    </div>
  {:else if many.length > 1}
    <div class="hero">
      <span class="big"><Icon name="copy" size={26} /></span>
      <strong>{many.length} items selected</strong>
      <small>
        {manySize > 0 ? `${sizeLabel(manySize)} in files` : "Folders only"}
      </small>
    </div>
    <div class="buttons">
      <button class="btn dl" onclick={() => sftp.download(many)}>
        <Icon name="download" size={15} /> Download all
      </button>
      <button
        class="btn del"
        onclick={() => sftp.askRemove(many)}
        aria-label="Delete {many.length} items"
        title="Delete"
      >
        <Icon name="trash" size={15} />
      </button>
    </div>
  {:else}
    <div class="empty">
      <span class="big"><Icon name="file" size={26} /></span>
      <p>Select a file or folder to see its details.</p>
      <p class="tips">
        Ctrl-click or Shift-click to select several. Right-click for more
        actions.
      </p>
    </div>
  {/if}
</aside>

<style>
  .details {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-height: 0;
    padding: 0 14px 16px;
    border-left: 1px solid var(--border);
    background: color-mix(in srgb, var(--card) 70%, var(--bg));
    overflow-y: auto;
  }
  .head {
    display: flex;
    align-items: center;
    height: 34px;
    margin: 0 -14px;
    padding: 0 14px;
    border-bottom: 1px solid var(--border);
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--text-faint);
  }
  .hero,
  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding-top: 12px;
    text-align: center;
  }
  .hero strong {
    max-width: 100%;
    overflow-wrap: anywhere;
    font: 600 12.5px var(--font-mono);
    color: var(--text-strong);
  }
  .hero small {
    font-size: 11px;
    color: var(--text-faint);
  }
  .big {
    display: grid;
    place-items: center;
    width: 56px;
    height: 56px;
    margin-bottom: 6px;
    border-radius: 15px;
    color: var(--text-dim);
    background: var(--surface-2);
    border: 1px solid var(--border-strong);
  }
  .big.dir {
    color: var(--accent-text);
    background: var(--accent-soft);
    border-color: var(--accent-border);
  }
  .big.warn {
    color: var(--warning);
    background: rgba(251, 191, 36, 0.1);
    border-color: rgba(251, 191, 36, 0.3);
  }

  dl {
    display: grid;
    margin: 0;
  }
  dl > div {
    display: flex;
    justify-content: space-between;
    gap: 14px;
    padding: 9px 0;
    border-top: 1px solid var(--border);
    font-size: 11px;
  }
  dl > div:last-child {
    border-bottom: 1px solid var(--border);
  }
  dt {
    flex: none;
    color: var(--text-faint);
  }
  dd {
    margin: 0;
    min-width: 0;
    text-align: right;
    font: 11px var(--font-mono);
    color: var(--text-dim);
  }
  .path {
    flex-direction: column;
    gap: 4px;
  }
  .path dd {
    text-align: left;
    overflow-wrap: anywhere;
  }

  .buttons {
    display: flex;
    gap: 8px;
  }
  .dl {
    flex: 1;
    color: var(--accent-text);
    background: var(--accent-soft);
    border-color: var(--accent-border);
  }
  .dl:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent-soft) 70%, var(--surface-3));
  }
  .del {
    width: 38px;
    padding: 0;
    color: var(--danger);
    background: var(--danger-soft);
    border-color: rgba(248, 113, 113, 0.3);
  }
  .more {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 10px;
  }
  .link {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 2px;
    border: none;
    background: none;
    font-size: 11.5px;
    color: var(--text-dim);
  }
  .link:hover {
    color: var(--text-strong);
  }

  .empty p {
    max-width: 200px;
    font-size: 12px;
    color: var(--text-dim);
  }
  .empty .tips {
    margin-top: 8px;
    font-size: 11px;
    color: var(--text-faint);
  }
</style>