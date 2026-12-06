<script lang="ts">
  import { sftp } from "../stores/sftp.svelte";
  import { nameProblem, octal } from "../files";
  import { focus } from "../actions";
  import Modal from "./Modal.svelte";

  const d = $derived(sftp.dialog);

  // ---- name dialogs (new folder, rename) ----
  let name = $state("");
  let busy = $state(false);
  let touched = $state(false);

  // ---- permissions dialog ----
  // bit index: owner r w x, group r w x, others r w x  (8 down to 0)
  let bits = $state(0o644);
  const groups = ["Owner", "Group", "Others"] as const;
  const flags = [
    { label: "Read", bit: 4 },
    { label: "Write", bit: 2 },
    { label: "Execute", bit: 1 },
  ] as const;

  // Reset the form each time a dialog opens.
  $effect(() => {
    const cur = sftp.dialog;
    busy = false;
    touched = false;
    if (!cur) return;
    if (cur.kind === "mkdir") name = "";
    else if (cur.kind === "rename") name = cur.entry.name;
    else bits = cur.entry.perm & 0o777;
  });

  const problem = $derived(d && d.kind !== "chmod" ? nameProblem(name) : "");
  const clash = $derived.by(() => {
    if (!d || d.kind === "chmod") return false;
    if (d.kind === "rename" && name === d.entry.name) return false;
    return sftp.entries.some((e) => e.name === name);
  });
  const nameError = $derived(
    touched ? problem || (clash ? "Something with that name already exists." : "") : "",
  );

  function has(group: number, bit: number) {
    return (bits >> ((2 - group) * 3)) & bit ? true : false;
  }
  function toggle(group: number, bit: number) {
    bits ^= bit << ((2 - group) * 3);
  }

  async function submitName(e: SubmitEvent) {
    e.preventDefault();
    touched = true;
    if (!d || d.kind === "chmod" || problem || clash || busy) return;
    busy = true;
    const ok =
      d.kind === "mkdir"
        ? await sftp.mkdir(name)
        : await sftp.rename(d.entry, name);
    busy = false;
    if (ok) sftp.closeDialog();
  }

  async function submitChmod(e: SubmitEvent) {
    e.preventDefault();
    if (!d || d.kind !== "chmod" || busy) return;
    busy = true;
    const ok = await sftp.chmod(d.entry, bits);
    busy = false;
    if (ok) sftp.closeDialog();
  }
</script>

{#if d && d.kind !== "chmod"}
  <Modal
    title={d.kind === "mkdir" ? "New folder" : "Rename"}
    eyebrow={d.kind === "mkdir" ? "In " + sftp.cwd : d.entry.path}
    width={420}
    onclose={() => sftp.closeDialog()}
  >
    <form onsubmit={submitName}>
      <div class="field">
        <label for="sftp-name">
          {d.kind === "mkdir" ? "Folder name" : "New name"}
        </label>
        <input
          id="sftp-name"
          class="input"
          bind:value={name}
          oninput={() => (touched = true)}
          autocomplete="off"
          spellcheck="false"
          use:focus
        />
        {#if nameError}<p class="error-text">{nameError}</p>{/if}
      </div>
      <div class="actions">
        <button type="button" class="btn" onclick={() => sftp.closeDialog()}>
          Cancel
        </button>
        <button
          class="btn btn-primary"
          disabled={busy || !!problem || clash}
        >
          {d.kind === "mkdir" ? "Create" : "Rename"}
        </button>
      </div>
    </form>
  </Modal>
{:else if d && d.kind === "chmod"}
  <Modal
    title="Permissions"
    eyebrow={d.entry.name}
    width={400}
    onclose={() => sftp.closeDialog()}
  >
    <form onsubmit={submitChmod}>
      <div class="grid">
        <span></span>
        {#each flags as f}<span class="colhead">{f.label}</span>{/each}
        {#each groups as g, gi}
          <span class="rowhead">{g}</span>
          {#each flags as f}
            <label class="cell">
              <input
                type="checkbox"
                checked={has(gi, f.bit)}
                onchange={() => toggle(gi, f.bit)}
                aria-label="{g} {f.label}"
              />
            </label>
          {/each}
        {/each}
      </div>
      <p class="octal">
        <span>Numeric</span>
        <code>{octal(bits)}</code>
      </p>
      {#if d.entry.isDir}
        <p class="hint">
          This changes the folder itself, not the files inside it.
        </p>
      {/if}
      <div class="actions">
        <button type="button" class="btn" onclick={() => sftp.closeDialog()}>
          Cancel
        </button>
        <button
          class="btn btn-primary"
          disabled={busy || bits === (d.entry.perm & 0o777)}
        >
          Apply
        </button>
      </div>
    </form>
  </Modal>
{/if}

<style>
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 20px;
  }
  .grid {
    display: grid;
    grid-template-columns: 1fr repeat(3, 70px);
    align-items: center;
    row-gap: 4px;
  }
  .colhead {
    padding-bottom: 6px;
    text-align: center;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--text-faint);
  }
  .rowhead {
    font-size: 13px;
    color: var(--text);
  }
  .cell {
    display: grid;
    place-items: center;
    height: 36px;
    cursor: pointer;
  }
  .cell input {
    width: 16px;
    height: 16px;
    accent-color: var(--accent);
  }
  .octal {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 14px;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--input-bg);
    font-size: 12px;
    color: var(--text-dim);
  }
  .octal code {
    font: 600 14px var(--font-mono);
    color: var(--text-strong);
    letter-spacing: 0.1em;
  }
  .hint {
    margin-top: 10px;
  }
</style>