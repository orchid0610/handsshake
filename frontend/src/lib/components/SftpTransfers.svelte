<script lang="ts">
  import { sftp } from "../stores/sftp.svelte";
  import { sizeLabel, speedLabel } from "../files";
  import type { TransferEvent } from "../types";
  import Icon from "./Icon.svelte";

  const list = $derived(sftp.transfers);
  const running = $derived(sftp.activeTransfers);
  const finished = $derived(list.length - running);

  function pct(t: TransferEvent): number {
    if (t.state === "done") return 100;
    return t.total > 0 ? Math.min(100, (t.done / t.total) * 100) : 0;
  }

  function line(t: TransferEvent): string {
    switch (t.state) {
      case "running":
        return t.total > 0
          ? `${sizeLabel(t.done)} of ${sizeLabel(t.total)}${t.speed > 0 ? " · " + speedLabel(t.speed) : ""}`
          : "Starting…";
      case "done":
        return `Complete · ${sizeLabel(t.total)}`;
      case "canceled":
        return "Canceled";
      default:
        return t.error || "Failed";
    }
  }

  function where(t: TransferEvent): string {
    return t.direction === "download"
      ? `Downloaded to ${t.path}`
      : `Uploaded to ${t.path}`;
  }
</script>

<section class="transfers" aria-label="Transfers">
  <div class="head">
    <strong>Transfers</strong>
    <span class="pill" class:busy={running > 0}>
      {running > 0 ? `${running} running` : list.length ? "All complete" : "Idle"}
    </span>
    {#if finished > 0}
      <button class="clear" onclick={() => sftp.clearFinished()}>
        Clear completed
      </button>
    {/if}
  </div>

  {#if list.length > 0}
    <ul>
      {#each list as t (t.id)}
        <li class={t.state}>
          <span class="dir">
            <Icon name={t.direction === "download" ? "download" : "upload"} size={15} />
          </span>
          <div class="info">
            <span class="name selectable" title={t.name}>{t.name}</span>
            {#if t.state === "running"}
              <span class="track"><i style:width="{pct(t)}%"></i></span>
            {:else if t.state === "done"}
              <span class="sub selectable" title={where(t)}>{where(t)}</span>
            {/if}
          </div>
          <span class="status">{line(t)}</span>
          {#if t.state === "running"}
            <button
              class="icon-btn"
              onclick={() => sftp.cancelTransfer(t.id)}
              aria-label="Cancel {t.name}"
              title="Cancel"
            >
              <Icon name="x" size={14} />
            </button>
          {:else if t.state === "done"}
            <span class="ok"><Icon name="check" size={14} /></span>
          {:else}
            <span class="bad"><Icon name="alert" size={14} /></span>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .transfers {
    flex: none;
    border-top: 1px solid var(--border);
    background: color-mix(in srgb, var(--card) 80%, var(--bg));
  }
  .head {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 36px;
    padding: 0 18px;
  }
  .head strong {
    font-size: 12px;
    font-weight: 600;
    color: var(--text);
  }
  .pill {
    padding: 2px 8px;
    border-radius: 99px;
    font-size: 10px;
    color: var(--text-dim);
    background: var(--surface-3);
  }
  .pill.busy {
    color: var(--accent-text);
    background: var(--accent-soft);
  }
  .clear {
    margin-left: auto;
    padding: 4px 0;
    border: none;
    background: none;
    font-size: 11px;
    color: var(--text-faint);
  }
  .clear:hover {
    color: var(--text);
  }

  ul {
    margin: 0;
    padding: 0 0 4px;
    list-style: none;
    max-height: 168px;
    overflow-y: auto;
  }
  li {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 7px 18px;
  }
  .dir {
    display: grid;
    place-items: center;
    flex: none;
    width: 30px;
    height: 30px;
    border-radius: 8px;
    color: var(--text-dim);
    background: var(--surface-2);
    border: 1px solid var(--border);
  }
  li.running .dir {
    color: var(--accent-text);
  }
  li.error .dir,
  li.canceled .dir {
    color: var(--danger);
  }
  .info {
    display: grid;
    flex: 1;
    gap: 4px;
    min-width: 0;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 11.5px var(--font-mono);
    color: var(--text);
  }
  .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 10px;
    color: var(--text-faint);
  }
  .track {
    display: block;
    height: 4px;
    border-radius: 4px;
    background: var(--surface-3);
    overflow: hidden;
  }
  .track i {
    display: block;
    height: 100%;
    border-radius: 4px;
    background: var(--accent-line);
    transition: width 0.12s linear;
  }
  .status {
    flex: none;
    max-width: 38%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 10.5px var(--font-mono);
    color: var(--text-faint);
  }
  li.error .status,
  li.canceled .status {
    color: var(--danger);
  }
  .ok {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    color: var(--success);
    background: rgba(75, 209, 155, 0.12);
  }
  .bad {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    color: var(--danger);
  }
</style>