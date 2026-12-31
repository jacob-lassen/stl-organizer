<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'

  let tags = $state({ type: [], setting: [], loose: [] })
  let name = $state('')
  let group = $state('loose')

  const sections = $derived([
    { title: 'Type', tags: tags.type },
    { title: 'Setting', tags: tags.setting },
    { title: 'Loose', tags: tags.loose.toSorted((a, b) => a.name.localeCompare(b.name)) },
  ])

  onMount(load)

  async function load() {
    tags = await api('GET', 'tags')
  }

  async function add(event) {
    event.preventDefault()
    await api('POST', 'tags', { name, group })
    name = ''
    await load()
  }

  async function remove(tag) {
    await api('DELETE', `tags/${encodeURIComponent(tag)}`)
    await load()
  }
</script>

<h1>Tags</h1>

<form onsubmit={add}>
  <input bind:value={name} aria-label="New tag" placeholder="New tag">
  <select bind:value={group} aria-label="Where the tag goes">
    <option value="loose">Loose</option>
    <option value="type">Type</option>
    <option value="setting">Setting</option>
  </select>
  <button class="add">Add</button>
</form>

{#each sections as section (section.title)}
  <section>
    <h2>{section.title}</h2>
    <div class="tags">
      {#each section.tags as tag (tag.name)}
        <button
          class="tag"
          title="Not used. Click to remove"
          aria-label="Remove {tag.name}"
          onclick={() => remove(tag.name)}
        >
          {tag.name} <span>{tag.kits}</span> ×
        </button>
      {/each}
    </div>
  </section>
{/each}

<style>
  form {
    display: flex;
    gap: 8px;
    max-width: 520px;
  }

  input {
    flex: 1;
    min-width: 0;
  }

  select {
    width: 130px;
  }

  .add {
    padding: 0.45em 0.95em;
    border: 1px solid var(--selected);
    border-radius: var(--corner);
    background: var(--selected);
    color: var(--selected-text);
    font-weight: 600;
  }

  section {
    max-width: 900px;
    margin-top: 28px;
  }

  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .tag {
    max-width: 100%;
    padding: 3px 9px;
    border: 1px dashed var(--border);
    border-radius: var(--corner);
    background: none;
    overflow-wrap: anywhere;
  }

  .tag:hover {
    background: var(--hover);
  }

  .tag span {
    color: var(--quiet);
    font-size: 0.85em;
  }
</style>
