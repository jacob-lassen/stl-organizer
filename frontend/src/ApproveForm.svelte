<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'

  let { id, form, approved } = $props()

  let producers = $state([])
  let tags = $state({ type: [], setting: [], loose: [] })

  const producer = $derived(producers.find((p) => p.name === form.producer.trim().toLowerCase()))
  const ready = $derived(form.producer.trim() && form.name.trim())
  const groups = $derived([
    { title: 'Type', names: tags.type.map((tag) => tag.name) },
    { title: 'Setting', names: tags.setting.map((tag) => tag.name) },
  ])
  // The loose tags are one text, such as "forest, reeds". What is offered while
  // typing replaces the whole text, so it starts with the tags before the last comma.
  const beforeLastTag = $derived(form.looseTags.match(/^(.*,\s*)?/)[0])
  const offeredTags = $derived(
    tags.loose.map((tag) => tag.name).filter((name) => !splitTags(beforeLastTag).includes(name)),
  )

  onMount(async () => {
    producers = await api('GET', 'producers')
    tags = await api('GET', 'tags')
  })

  function toggle(tag) {
    form.tags = form.tags.includes(tag) ? form.tags.filter((other) => other !== tag) : [...form.tags, tag]
  }

  function splitTags(text) {
    return text.split(',').map((tag) => tag.trim().toLowerCase())
  }

  async function approve() {
    // Another item can be open when the ingest is done, and then id and form
    // are that item's.
    const approvedId = id
    const approvedForm = form
    approvedForm.ingesting = true
    try {
      const { producer, collection, name } = approvedForm
      const tags = [...approvedForm.tags, ...splitTags(approvedForm.looseTags)]
      await api('POST', `inbox/${approvedId}/approve`, { producer, collection, name, tags })
      await approved(approvedId)
    } finally {
      approvedForm.ingesting = false
    }
  }
</script>

<fieldset disabled={form.ingesting}>
  <label>
    Producer
    <input bind:value={form.producer} list="producers" autocomplete="off">
  </label>
  <datalist id="producers">
    {#each producers as { name } (name)}<option value={name}></option>{/each}
  </datalist>

  <label>
    <span>Collection <span class="quiet">(optional)</span></span>
    <input bind:value={form.collection} list="collections" autocomplete="off">
  </label>
  <datalist id="collections">
    {#each producer?.collections as name (name)}<option value={name}></option>{/each}
  </datalist>

  <label>
    Name
    <input bind:value={form.name} autocomplete="off">
  </label>

  {#if ready}
    {#each groups as group (group.title)}
      <h3>{group.title}</h3>
      <div class="tags">
        {#each group.names as tag (tag)}
          <button
            class={['tag', { selected: form.tags.includes(tag) }]}
            aria-pressed={form.tags.includes(tag)}
            onclick={() => toggle(tag)}
          >
            {tag}
          </button>
        {/each}
      </div>
    {/each}
    <label class="loose">
      <span>Loose <span class="quiet">(separate tags with commas)</span></span>
      <input bind:value={form.looseTags} list="loose" autocomplete="off" placeholder="forest, reeds">
    </label>
    <datalist id="loose">
      {#each offeredTags as name (name)}<option value={beforeLastTag + name}></option>{/each}
    </datalist>
  {:else}
    <p class="quiet">Fill in producer and name to go on to tags.</p>
  {/if}

  <button class="approve" disabled={!ready} onclick={approve}>
    {form.ingesting ? 'Ingesting…' : 'Approve'}
  </button>
</fieldset>

<style>
  fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }

  label {
    display: block;
    margin-bottom: 14px;
    font-weight: 600;
  }

  label input {
    display: block;
    width: 100%;
    margin-top: 4px;
    font-weight: 400;
  }

  .quiet {
    color: var(--quiet);
    font-weight: 400;
  }

  h3 {
    margin: 16px 0 6px;
    font-size: 0.93em;
    font-weight: 600;
  }

  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .loose {
    margin-top: 16px;
  }

  .tag {
    max-width: 100%;
    padding: 3px 9px;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    overflow-wrap: anywhere;
  }

  .tag:hover {
    background: var(--hover);
  }

  .tag.selected {
    border-color: var(--selected);
    background: var(--selected);
    color: var(--selected-text);
  }

  .approve {
    margin-top: 18px;
    padding: 0.45em 0.95em;
    border: 1px solid var(--selected);
    border-radius: var(--corner);
    background: var(--selected);
    color: var(--selected-text);
    font-weight: 600;
  }

  button:disabled {
    cursor: default;
  }

  .approve:disabled {
    opacity: 0.4;
  }
</style>
