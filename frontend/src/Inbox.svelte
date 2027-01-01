<script module>
  // What is filled in for each item, by the item's id. It is kept outside the
  // page, so it is still there after a look at another page or item.
  const forms = $state({})
</script>

<script>
  import { api } from './api.js'
  import { madeBy } from './Gallery.svelte'
  import KitForm, { formFor } from './KitForm.svelte'
  import KitPicker from './KitPicker.svelte'

  let { items, reload } = $props()

  let openId = $state()
  let picking = $state(false)
  let newest = 0

  const open = $derived(items.find((item) => item.id === openId))
  const form = $derived(forms[openId])
  // Whether the fields are still those of a picked kit, and not changed by hand.
  const isPicked = $derived(
    form?.picked && ['producer', 'collection', 'name'].every((field) => form[field] === form.picked[field]),
  )

  // The first item that can be ingested is opened when the page is entered, and when
  // the open one is gone or turns out to be ingested already. Otherwise the open item
  // stays open, also when new ones appear above it.
  $effect(() => {
    if (open && open.status !== 'ingested') return
    const first = items.find((item) => item.status === 'ready')
    if (first) openItem(first)
    else openId = undefined
  })

  // Runs when an item is opened, and again when its producer, collection or name changes.
  $effect(() => {
    if (form) loadMatch()
  })

  function openItem(item) {
    forms[item.id] ??= formFor({ producer: '', collection: '', name: item.name, tags: [] })
    openId = item.id
  }

  // Fills in form.match, the kit that the item's files would be added to.
  async function loadMatch() {
    const asked = form // another item can be open when the answer comes
    const { producer, collection, name } = asked
    const request = ++newest
    const isReady = producer.trim() && name.trim()
    const answer = isReady && (await api('GET', `inbox/match?${new URLSearchParams({ producer, collection, name })}`))
    // While typing, an older answer can come last. It is not used.
    if (request === newest) asked.match = answer?.kit
  }

  // From here it works as if the kit's producer, collection and name were typed.
  function pick({ producer, collection, name }) {
    // A second pick in a row keeps what was there before the first.
    if (!isPicked) {
      form.fieldsBeforePick = { producer: form.producer, collection: form.collection, name: form.name }
    }
    form.picked = { producer, collection, name }
    Object.assign(form, form.picked)
  }

  function undoPick() {
    Object.assign(form, form.fieldsBeforePick)
    form.picked = undefined
  }

  // The form is removed after the item is, because an item dropped later with
  // the same file name gets the same id.
  async function approve(id, kit) {
    await api('POST', `inbox/${id}/approve`, kit)
    await reload()
    delete forms[id]
    if (form) loadMatch() // the open item can have the name of the kit that was just made
  }
</script>

<section class="list">
  <header>
    <h1>Inbox</h1>
    <span class="quiet">Zips and folders in _inbox</span>
  </header>
  {#each items as item (item.id)}
    <button
      class={{ selected: item.id === openId }}
      aria-current={item.id === openId ? 'true' : undefined}
      disabled={item.status === 'ingested'}
      onclick={() => openItem(item)}
    >
      <span class="thumbnail">
        {#if item.thumbnail}<img src={item.thumbnail} alt="">{/if}
      </span>
      <span class="text">
        <strong>{item.name}</strong>
        <span class="quiet">{item.file}</span>
        {#if item.status === 'checking'}
          <span class="quiet">Checking…</span>
        {:else if item.status === 'ingested'}
          <span class="ingested">Already ingested as {item.ingestedAs}</span>
        {/if}
      </span>
    </button>
  {:else}
    <p class="quiet">The Inbox is empty. Drop zips or folders in <b>_inbox</b> on the drive.</p>
  {/each}
</section>

{#if open}
  <section class="open">
    <div>
      {#if open.thumbnail}
        <img src={open.thumbnail} alt={open.name}>
      {:else}
        <div class="no-picture">No picture</div>
      {/if}
      <p class="quiet file">{open.file}</p>
    </div>
    {#key open.id}
      <KitForm
        {form}
        buttonText={form.saving ? 'Ingesting…' : 'Approve'}
        save={(kit) => approve(open.id, kit)}
        locked={form.match?.tags}
        waitText={open.status === 'checking' ? 'Still checking the zip. You can approve when it is done.' : ''}
      >
        {#snippet above()}
          <button class="pick" onclick={() => (picking = true)}>Add to existing kit…</button>
        {/snippet}
        {#snippet message()}
          {#if form.match}
            <p class="message" role="status">
              The files will be added to <b>{form.match.name}</b> ({madeBy(form.match)}).
              {#if isPicked}<button onclick={undoPick}>Undo</button>{/if}
            </p>
          {/if}
        {/snippet}
      </KitForm>
    {/key}
  </section>
{/if}

{#if picking}
  <KitPicker onpick={pick} onclose={() => (picking = false)} />
{/if}

<style>
  .quiet {
    color: var(--quiet);
    font-size: 0.87em;
  }

  .list {
    width: 370px;
    flex: none;
    overflow: auto;
    background: var(--panel);
  }

  header {
    display: flex;
    align-items: baseline;
    gap: 14px;
    padding: 22px 14px 8px;
  }

  .list p {
    margin: 0;
    padding: 14px;
  }

  .list button {
    display: flex;
    align-items: center;
    gap: 13px;
    width: 100%;
    padding: 10px 14px;
    border: 0;
    background: none;
    text-align: left;
  }

  .list button:disabled {
    cursor: default;
  }

  .list button:disabled .thumbnail {
    opacity: 0.45;
  }

  .ingested {
    color: var(--warning);
    font-size: 0.87em;
  }

  .list button:enabled:hover,
  .list button.selected {
    background: var(--hover);
  }

  .list button.selected {
    box-shadow: inset 4px 0 var(--selected);
  }

  .thumbnail {
    width: 60px;
    height: 60px;
    flex: none;
    border-radius: var(--corner);
    background: var(--hover);
    overflow: hidden;
  }

  .thumbnail img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .text {
    min-width: 0;
  }

  .text > * {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  strong {
    font-weight: 600;
  }

  .open {
    flex: 1;
    min-width: 0;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 440px));
    align-content: start;
    gap: 28px;
    padding: 22px;
    overflow: auto;
  }

  .open img {
    display: block;
    max-width: 100%;
    max-height: 75vh;
    border-radius: var(--corner);
  }

  .no-picture {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    border-radius: var(--corner);
    background: var(--hover);
    color: var(--quiet);
  }

  .pick {
    margin-bottom: 16px;
    padding: 0.45em 0.95em;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    font-weight: 500;
  }

  .pick:hover {
    background: var(--hover);
  }

  .message {
    margin: 0 0 14px;
    padding: 9px 12px;
    border-left: 4px solid var(--selected);
    background: var(--panel);
    overflow-wrap: anywhere;
  }

  .message button {
    padding: 0 4px;
    border: 0;
    background: none;
    text-decoration: underline;
  }

  .file {
    margin: 8px 0 0;
    overflow-wrap: anywhere;
  }
</style>
