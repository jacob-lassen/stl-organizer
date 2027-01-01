<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'

  // kits are the kits shown, and chosen the names of the chosen tags.
  let { kits, chosen = $bindable() } = $props()

  let tags = $state({ type: [], setting: [], loose: [] })

  const sections = $derived([
    { title: 'Type', tags: shown(tags.type) },
    { title: 'Setting', tags: shown(tags.setting) },
    { title: 'Loose', tags: shown(tags.loose).sort((a, b) => a.name.localeCompare(b.name)) },
  ])

  onMount(async () => {
    tags = await api('GET', 'tags')
  })

  // Returns the tags on the shown kits, with the number of those kits. A chosen tag
  // stays also when none of them has it, so it can be clicked again to undo it.
  function shown(tags) {
    return tags
      .map(({ name }) => ({ name, kits: kits.filter((kit) => kit.tags.includes(name)).length }))
      .filter((tag) => tag.kits > 0 || chosen.includes(tag.name))
  }

  function toggle(name) {
    chosen = chosen.includes(name) ? chosen.filter((tag) => tag !== name) : [...chosen, name]
  }
</script>

<div class="column">
  {#each sections as section (section.title)}
    <h2>{section.title}</h2>
    {#each section.tags as tag (tag.name)}
      <button
        class={{ selected: chosen.includes(tag.name) }}
        aria-pressed={chosen.includes(tag.name)}
        onclick={() => toggle(tag.name)}
      >
        {tag.name} <span>{tag.kits}</span>
      </button>
    {/each}
  {/each}
</div>

<style>
  .column {
    width: 212px;
    flex: none;
    padding: 22px 12px;
    overflow: auto;
  }

  h2 {
    margin: 18px 8px 5px;
    font-size: 14px;
  }

  h2:first-child {
    margin-top: 6px;
  }

  button {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 5px 8px;
    border: 0;
    border-radius: var(--corner);
    background: none;
    text-align: left;
    overflow-wrap: anywhere;
  }

  button:hover {
    background: var(--hover);
  }

  button.selected {
    background: var(--selected);
    color: var(--selected-text);
    font-weight: 600;
  }

  span {
    flex: none;
    font-size: 0.87em;
    opacity: 0.75;
  }
</style>
