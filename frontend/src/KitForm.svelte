<script module>
  // Returns the form for a kit, with what is filled in from the start.
  export function formFor({ producer, collection, name, tags }) {
    return { producer, collection, name, tags, typedTag: '', saving: false }
  }
</script>

<script>
  import { onMount } from 'svelte'
  import { api } from './api.js'
  import LooseTags from './LooseTags.svelte'

  // form comes from formFor, and save gets the kit when the button is clicked.
  // locked has tags that are shown but can't be changed. above and message are
  // shown above the fields, and between the fields and the tags. waitText is beside
  // the button, which can't be clicked as long as there is one.
  let { form, buttonText, save, locked = [], above, message, waitText = '' } = $props()

  let producers = $state([])
  let tags = $state()

  const producer = $derived(producers.find((p) => p.name === form.producer.trim().toLowerCase()))
  const ready = $derived(form.producer.trim() && form.name.trim())
  const groups = $derived([
    { title: 'Type', names: tags?.type.map((tag) => tag.name) ?? [] },
    { title: 'Setting', names: tags?.setting.map((tag) => tag.name) ?? [] },
  ])
  const loose = $derived(form.tags.filter((tag) => !isGrouped(tag) && !locked.includes(tag)))
  const lockedLoose = $derived(locked.filter((tag) => !isGrouped(tag)))

  onMount(load)

  async function load() {
    producers = await api('GET', 'producers')
    tags = await api('GET', 'tags')
  }

  function isGrouped(tag) {
    return groups.some((group) => group.names.includes(tag))
  }

  function setLoose(names) {
    form.tags = [...form.tags.filter((tag) => !loose.includes(tag)), ...names]
  }

  function toggle(tag) {
    form.tags = form.tags.includes(tag) ? form.tags.filter((other) => other !== tag) : [...form.tags, tag]
  }

  async function submit() {
    // Another form can be open when the save is done.
    const submitted = form
    submitted.saving = true
    try {
      const { producer, collection, name, tags, typedTag } = submitted
      await save({ producer, collection, name, tags: [...tags, typedTag] })
    } finally {
      submitted.saving = false
    }
    load() // the save can have added a producer, collection or tag
  }
</script>

{#snippet lockedTag(tag)}
  <span class="tag locked" title="Already on the kit">{tag} <span class="lock">🔒</span></span>
{/snippet}

<fieldset disabled={form.saving}>
  {@render above?.()}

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

  {@render message?.()}

  {#if !ready}
    <p class="quiet">Fill in producer and name to go on to tags.</p>
  {:else if tags}
    {#each groups as group (group.title)}
      <h3>{group.title}</h3>
      <div class="tags">
        {#each group.names as tag (tag)}
          {#if locked.includes(tag)}
            {@render lockedTag(tag)}
          {:else}
            <button
              class={['tag', { selected: form.tags.includes(tag) }]}
              aria-pressed={form.tags.includes(tag)}
              onclick={() => toggle(tag)}
            >
              {tag}
            </button>
          {/if}
        {/each}
      </div>
    {/each}
    <h3>Loose</h3>
    {#if lockedLoose.length > 0}
      <div class="tags above-loose">
        {#each lockedLoose as tag (tag)}{@render lockedTag(tag)}{/each}
      </div>
    {/if}
    <LooseTags
      bind:chosen={() => loose, setLoose}
      bind:typed={form.typedTag}
      known={tags.loose}
      {locked}
    />
  {/if}

  <!-- Without preventDefault the loose tags lose focus, their list closes, and the button moves before the click. -->
  <div class="bottom">
    <button
      class="save"
      disabled={!ready || waitText !== ''}
      onmousedown={(event) => event.preventDefault()}
      onclick={submit}
    >
      {buttonText}
    </button>
    {#if waitText}<span class="quiet">{waitText}</span>{/if}
  </div>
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

  .above-loose {
    margin-bottom: 6px;
  }

  .tag {
    max-width: 100%;
    padding: 3px 9px;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: none;
    overflow-wrap: anywhere;
  }

  button.tag:hover {
    background: var(--hover);
  }

  .tag.selected {
    border-color: var(--selected);
    background: var(--selected);
    color: var(--selected-text);
  }

  .tag.locked {
    border-color: var(--quiet);
    background: var(--hover);
  }

  /* Without its own colour, as amber is for warnings. */
  .lock {
    filter: grayscale(1);
  }

  .bottom {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 18px;
  }

  .save {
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

  .save:disabled {
    opacity: 0.4;
  }
</style>
