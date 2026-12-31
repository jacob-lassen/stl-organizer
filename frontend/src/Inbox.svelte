<script>
  let { items } = $props()

  let openId = $state()

  const open = $derived(items.find((item) => item.id === openId))

  // The first item is opened when the page is entered and when the open one is
  // gone. Otherwise the open item stays open, also when new ones appear above it.
  $effect(() => {
    if (!open) openId = items[0]?.id
  })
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
      onclick={() => (openId = item.id)}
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
    {#if open.thumbnail}
      <img src={open.thumbnail} alt={open.name}>
    {:else}
      <div class="no-picture">No picture</div>
    {/if}
    <h2>{open.name}</h2>
    <p class="quiet">{open.file}</p>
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
    width: 100%;
    max-width: 440px;
    aspect-ratio: 1;
    border-radius: var(--corner);
    background: var(--hover);
    color: var(--quiet);
  }

  .open h2 {
    margin: 14px 0 0;
    overflow-wrap: anywhere;
  }

  .open p {
    margin: 4px 0 0;
    overflow-wrap: anywhere;
  }
</style>
