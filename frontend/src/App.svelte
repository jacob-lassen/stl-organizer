<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'
  import Browse from './Browse.svelte'
  import Inbox from './Inbox.svelte'
  import Tags from './Tags.svelte'
  import Toaster from './Toaster.svelte'

  const pages = ['Browse', 'Inbox', 'Tags']

  let current = $state('Browse')
  let inbox = $state([])

  // Asks again and again, so dropped files appear by themselves. It is done
  // here and not on the Inbox page, because the menu shows the number of items.
  onMount(() => {
    loadInbox()
    setInterval(loadInbox, 2000)
  })

  async function loadInbox() {
    inbox = await api('GET', 'inbox')
  }
</script>

<nav>
  <strong>STL Organizer</strong>
  {#each pages as page (page)}
    <button
      class={{ selected: page === current }}
      aria-current={page === current ? 'page' : undefined}
      onclick={() => (current = page)}
    >
      {page}
      {#if page === 'Inbox' && inbox.length > 0}
        <span>{inbox.length}</span>
      {/if}
    </button>
  {/each}
</nav>

<main class={{ columns: current !== 'Tags' }}>
  {#if current === 'Browse'}
    <Browse />
  {:else if current === 'Inbox'}
    <Inbox items={inbox} reload={loadInbox} />
  {:else if current === 'Tags'}
    <Tags />
  {/if}
</main>

<Toaster />

<style>
  nav {
    width: 160px;
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 22px 10px;
    background: var(--menu);
  }

  strong {
    padding: 0 10px 16px;
    font-size: 17px;
    font-weight: 600;
    line-height: 1.15;
  }

  button {
    display: flex;
    justify-content: space-between;
    padding: 8px 10px;
    border: 0;
    border-radius: var(--corner);
    background: none;
    text-align: left;
  }

  button:hover {
    background: var(--hover);
  }

  button.selected {
    background: var(--selected);
    color: var(--selected-text);
    font-weight: 600;
  }

  main {
    flex: 1;
    min-width: 0;
    padding: 22px;
    overflow: auto;
  }

  /* Browse and Inbox fill the space with columns that scroll separately. */
  main.columns {
    display: flex;
    padding: 0;
  }
</style>
