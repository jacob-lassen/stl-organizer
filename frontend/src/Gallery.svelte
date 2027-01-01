<script module>
  // Returns who made a kit, such as loot studios / vampires.
  export function madeBy({ producer, collection }) {
    return collection ? `${producer} / ${collection}` : producer
  }
</script>

<script>
  // onpick gets the kit that is clicked, and its button. --kit-width sets how
  // narrow a kit can get.
  let { kits, selectedId, onpick } = $props()
</script>

<div class="gallery">
  {#each kits as kit (kit.id)}
    <button
      class={{ selected: kit.id === selectedId }}
      aria-current={kit.id === selectedId ? 'true' : undefined}
      onclick={(event) => onpick(kit, event.currentTarget)}
    >
      <span class="picture">
        {#if kit.thumbnail}<img src={kit.thumbnail} alt="" loading="lazy">{:else}No picture{/if}
      </span>
      <strong>{kit.name}</strong>
      <span class="quiet">{madeBy(kit)}</span>
    </button>
  {/each}
</div>

<style>
  .gallery {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(var(--kit-width), 1fr));
    gap: 18px 10px;
  }

  /* A button puts its contents halfway down, but a grid can put them at the top. */
  button {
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

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .selected .picture {
    outline: 3px solid var(--selected);
    outline-offset: 2px;
  }

  strong {
    padding: 8px 2px 0;
    font-weight: 600;
    line-height: 1.25;
  }

  .quiet {
    padding: 0 2px;
    color: var(--quiet);
    font-size: 0.87em;
  }
</style>
