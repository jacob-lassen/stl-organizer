<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'
  import Gallery from './Gallery.svelte'

  // onpick gets the kit that is clicked. onclose is called after that, and when
  // the dialog is closed without a pick.
  let { onpick, onclose } = $props()

  let dialog
  let input
  let kits = $state()
  let search = $state('')
  let newest = 0

  onMount(() => {
    dialog.showModal()
    input.focus()
  })

  // Runs at the start, and again when search changes.
  $effect(() => {
    loadKits()
  })

  async function loadKits() {
    const request = ++newest
    const found = await api('GET', `kits?${new URLSearchParams({ search })}`)
    // While typing, an older answer can come last. It is not used.
    if (request === newest) kits = found
  }

  function pick(kit) {
    onpick(kit)
    dialog.close()
  }
</script>

<!-- closedby="any" also closes it with a click beside it. -->
<dialog bind:this={dialog} closedby="any" aria-labelledby="add-to-which-kit" {onclose}>
  <div class="inside">
    <header>
      <h2 id="add-to-which-kit">Add to which kit?</h2>
      <button onclick={() => dialog.close()}>Close</button>
    </header>
    <input
      type="search"
      bind:this={input}
      bind:value={search}
      aria-label="Search"
      placeholder="Search name, producer, collection or tag"
    >
    <div class="kits">
      {#if kits?.length === 0}
        <div class="quiet">No kits match.</div>
      {:else if kits}
        <Gallery {kits} onpick={pick} --kit-width="140px" />
      {/if}
    </div>
  </div>
</dialog>

<style>
  dialog {
    width: min(900px, 90vw);
    height: 80vh;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: var(--page);
    color: var(--text);
  }

  dialog::backdrop {
    background: #000a;
  }

  .inside {
    display: flex;
    flex-direction: column;
    gap: 14px;
    height: 100%;
    padding: 20px;
  }

  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  h2 {
    margin: 0;
  }

  button {
    padding: 0.45em 0.95em;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    font-weight: 500;
  }

  button:hover {
    background: var(--hover);
  }

  .kits {
    flex: 1;
    min-height: 0;
    padding: 3px; /* room for the outline of a kit with focus */
    overflow: auto;
  }

  .quiet {
    color: var(--quiet);
    font-size: 0.87em;
  }
</style>
