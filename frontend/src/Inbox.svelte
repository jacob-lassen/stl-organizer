<script module>
  // What is filled in for each item, by the item's id. It is kept outside the
  // page, so it is still there after a look at another page or item.
  const forms = $state({})
</script>

<script>
  import { api } from './api.js'
  import KitForm from './KitForm.svelte'

  let { items, reload } = $props()

  let openId = $state()

  const open = $derived(items.find((item) => item.id === openId))

  // The first item is opened when the page is entered and when the open one is
  // gone. Otherwise the open item stays open, also when new ones appear above it.
  $effect(() => {
    if (open) return
    if (items.length > 0) openItem(items[0])
    else openId = undefined
  })

  function openItem(item) {
    forms[item.id] ??= {
      producer: '',
      collection: '',
      name: item.name,
      tags: [],
      typedTag: '',
      saving: false,
    }
    openId = item.id
  }

  // The form is removed after the item is, because an item dropped later with
  // the same file name gets the same id.
  async function approve(id, kit) {
    await api('POST', `inbox/${id}/approve`, kit)
    await reload()
    delete forms[id]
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
      onclick={() => openItem(item)}
    >
      <span class="thumbnail">
        {#if item.thumbnail}<img src={item.thumbnail} alt="">{/if}
      </span>
      <span class="text">
        <strong>{item.name}</strong>
        <span class="quiet">{item.file}</span>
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
      <p class="quiet">{open.file}</p>
    </div>
    {#key open.id}
      <KitForm
        form={forms[open.id]}
        button={forms[open.id].saving ? 'Ingesting…' : 'Approve'}
        save={(kit) => approve(open.id, kit)}
      />
    {/key}
  </section>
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

  button {
    display: flex;
    align-items: center;
    gap: 13px;
    width: 100%;
    padding: 10px 14px;
    border: 0;
    background: none;
    text-align: left;
  }

  button:hover,
  button.selected {
    background: var(--hover);
  }

  button.selected {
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

  .open p {
    margin: 8px 0 0;
    overflow-wrap: anywhere;
  }
</style>
