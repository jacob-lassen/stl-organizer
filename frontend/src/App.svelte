<script>
  import Tags from './Tags.svelte'
  import Toaster from './Toaster.svelte'

  const pages = ['Browse', 'Inbox', 'Tags']

  let current = $state('Browse')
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
    </button>
  {/each}
</nav>

<main>
  {#if current === 'Tags'}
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
</style>
