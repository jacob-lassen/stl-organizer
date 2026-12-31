<script>
  import { onMount, tick } from 'svelte'
  import { api } from './api.js'

  let kits = $state([])
  let open = $state()

  onMount(async () => {
    kits = await api('GET', 'kits')
  })

  async function openKit(id, button) {
    open = await api('GET', `kits/${id}`)
    // The side panel makes the gallery narrower, which can move the kit out of view.
    await tick()
    button.scrollIntoView({ block: 'nearest' })
  }
</script>

{#snippet madeBy(kit)}
  {kit.producer}{#if kit.collection}{' / '}{kit.collection}{/if}
{/snippet}

<section class="gallery">
  {#each kits as kit (kit.id)}
    <button
      class={{ kit: true, selected: kit.id === open?.id }}
      aria-current={kit.id === open?.id ? 'true' : undefined}
      onclick={(event) => openKit(kit.id, event.currentTarget)}
    >
      <span class="picture">
        {#if kit.thumbnail}<img src={kit.thumbnail} alt="" loading="lazy">{:else}No picture{/if}
      </span>
      <strong>{kit.name}</strong>
      <span class="quiet">{@render madeBy(kit)}</span>
    </button>
  {/each}
</section>

{#if open}
  {#key open.id}
    <aside>
      <div class="actions">
        <button onclick={() => api('POST', `kits/${open.id}/open-folder`)}>Open folder</button>
        <button onclick={() => (open = undefined)}>Close</button>
      </div>
      <h2>{open.name}</h2>
      <p class="quiet">{@render madeBy(open)}</p>
      {#each open.pictures as picture (picture)}
        <img src={picture} alt={open.name}>
      {:else}
        <div class="picture">No picture</div>
      {/each}
      <div class="tags">
        {#each open.tags as tag (tag)}
          <span class="tag">{tag}</span>
        {/each}
      </div>
    </aside>
  {/key}
{/if}

<style>
  .quiet {
    color: var(--quiet);
    font-size: 0.87em;
  }

  .gallery {
    flex: 1;
    min-width: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
    align-content: start;
    gap: 18px 10px;
    padding: 22px;
    overflow: auto;
  }

  /* A button puts its contents halfway down, but a grid can put them at the top. */
  .kit {
    display: grid;
    align-content: start;
    min-width: 0;
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
    overflow-wrap: anywhere;
    scroll-margin: 22px;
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

  .picture img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .kit.selected .picture {
    outline: 3px solid var(--selected);
    outline-offset: 2px;
  }

  strong {
    padding: 8px 2px 0;
    font-weight: 600;
    line-height: 1.25;
  }

  .kit .quiet {
    padding: 0 2px;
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

  .actions button {
    padding: 0.45em 0.95em;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    font-weight: 500;
  }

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

  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 16px;
  }

  .tag {
    max-width: 100%;
    padding: 3px 9px;
    border: 1px solid var(--border);
    border-radius: var(--corner);
  }
</style>
