<script>
  import { onMount, tick } from 'svelte'
  import { api } from './api.js'
  import Gallery, { madeBy } from './Gallery.svelte'
  import KitForm, { formFor } from './KitForm.svelte'
  import TagColumn from './TagColumn.svelte'

  let kits = $state([])
  let tags = $state({ type: [], setting: [], loose: [] })
  let search = $state('')
  let chosen = $state([])
  let open = $state()
  let form = $state() // what is filled in for the open kit
  let newest = 0

  const narrowed = $derived(search !== '' || chosen.length > 0)

  // Runs at the start, and again when search or chosen changes.
  $effect(() => {
    loadKits()
  })
  onMount(loadTags)

  async function loadKits() {
    const query = new URLSearchParams([['search', search], ...chosen.map((tag) => ['tag', tag])])
    const request = ++newest
    const found = await api('GET', `kits?${query}`)
    // While typing, an older answer can come last. It is not used.
    if (request === newest) kits = found
  }

  async function loadTags() {
    tags = await api('GET', 'tags')
  }

  function clear() {
    search = ''
    chosen = []
  }

  function show(kit) {
    open = kit
    form = formFor(kit)
  }

  async function save(id, changes) {
    const kit = await api('PATCH', `kits/${id}`, changes)
    // Another kit can be open when the save is done.
    if (open?.id === id) show(kit)
    loadKits()
    loadTags()
  }

  async function openKit(kit, button) {
    show(await api('GET', `kits/${kit.id}`))
    // The side panel makes the gallery narrower, which can move the kit out of view.
    await tick()
    button.scrollIntoView({ block: 'nearest' })
  }
</script>

<TagColumn {kits} {tags} bind:chosen />

<section>
  <div class="search">
    <input
      type="search"
      bind:value={search}
      aria-label="Search"
      placeholder="Search name, producer, collection or tag"
    >
    {#if narrowed}
      <button onclick={clear}>Clear</button>
    {/if}
  </div>
  {#if narrowed && kits.length === 0}
    <div class="quiet">No kits match.</div>
  {/if}
  <Gallery {kits} selectedId={open?.id} onpick={openKit} --kit-width="190px" />
</section>

{#if open}
  {#key open.id}
    <aside>
      <div class="actions">
        <button onclick={() => api('POST', `kits/${open.id}/open-folder`)}>Open folder</button>
        <button onclick={() => (open = undefined)}>Close</button>
      </div>
      <h2>{open.name}</h2>
      <p class="quiet">{madeBy(open)}</p>
      {#each open.pictures as picture (picture)}
        <img src={picture} alt={open.name}>
      {:else}
        <div class="picture">No picture</div>
      {/each}
      <div class="edit">
        <KitForm {form} buttonText="Save" save={(changes) => save(open.id, changes)} />
      </div>
    </aside>
  {/key}
{/if}

<style>
  .quiet {
    color: var(--quiet);
    font-size: 0.87em;
  }

  section {
    flex: 1;
    min-width: 0;
    padding: 22px;
    overflow: auto;
  }

  .search {
    display: flex;
    gap: 8px;
    margin-bottom: 22px;
  }

  .search input {
    flex: 1;
    min-width: 0;
    max-width: 440px;
  }

  .picture {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    border-radius: var(--corner);
    background: var(--hover);
    color: var(--quiet);
    font-size: 0.87em;
    overflow: hidden;
  }

  aside {
    width: 390px;
    flex: none;
    padding: 18px 20px;
    background: var(--panel);
    overflow: auto;
    overflow-wrap: anywhere;
  }

  .actions {
    display: flex;
    justify-content: space-between;
    margin-bottom: 12px;
  }

  .search button,
  .actions button {
    padding: 0.45em 0.95em;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    font-weight: 500;
  }

  .search button:hover,
  .actions button:hover {
    background: var(--hover);
  }

  h2 {
    margin: 0;
  }

  aside p {
    margin: 0 0 10px;
  }

  aside img {
    display: block;
    width: 100%;
    margin-bottom: 8px;
    border-radius: var(--corner);
  }

  .edit {
    margin-top: 16px;
  }
</style>
