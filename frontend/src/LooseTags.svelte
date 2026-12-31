<script>
  // chosen is the list of tags, typed is the text that is not a tag yet, and
  // known is the tags to offer, with their number of kits.
  let { chosen = $bindable(), typed = $bindable(), known } = $props()

  const id = $props.id()
  let focused = $state(false)
  let marked = $state() // the name of the offered tag picked with the arrows

  const text = $derived(clean(typed))
  const matches = $derived(
    known
      .filter((tag) => tag.name.includes(text) && !chosen.includes(tag.name))
      .toSorted((a, b) => b.name.startsWith(text) - a.name.startsWith(text) || b.kits - a.kits)
      .slice(0, 7),
  )
  const isNew = $derived(text && !chosen.includes(text) && !known.some((tag) => tag.name === text))
  const offered = $derived([
    ...matches.map((tag) => ({ name: tag.name, note: tag.kits })),
    ...(isNew ? [{ name: text, note: 'new tag' }] : []),
  ])

  // The server saves tags this way too.
  function clean(name) {
    return name.trim().toLowerCase()
  }

  function add(names) {
    chosen = [...new Set([...chosen, ...names.filter((name) => name)])]
    typed = ''
    marked = undefined
  }

  function addTyped() {
    add(typed.split(',').map(clean))
  }

  function input() {
    marked = undefined
    if (typed.includes(',')) addTyped()
  }

  function mark(step) {
    const index = offered.findIndex((tag) => tag.name === marked) + step
    marked = offered[Math.min(index, offered.length - 1)]?.name
  }

  function keydown(event) {
    if (event.key === 'Enter') {
      if (marked) add([marked])
      else addTyped()
    } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault() // the cursor stays where it is in the text
      mark(event.key === 'ArrowDown' ? 1 : -1)
    } else if (event.key === 'Backspace' && typed === '' && !event.repeat) {
      // Not when the key is held down, so clearing the text does not take tags with it.
      chosen = chosen.slice(0, -1)
    } else if (event.key === 'Escape') {
      event.currentTarget.blur()
    }
  }

  function blur() {
    focused = false
    marked = undefined
  }
</script>

<div class="field">
  <!-- A label, so a click anywhere in the box goes to the input. -->
  <label class="box" for={id}>
    {#each chosen as tag (tag)}
      <span class="tag">
        {tag}
        <button aria-label="Remove {tag}" onclick={() => (chosen = chosen.filter((other) => other !== tag))}>×</button>
      </span>
    {/each}
    <input
      {id}
      bind:value={typed}
      oninput={input}
      onkeydown={keydown}
      onfocus={() => (focused = true)}
      onblur={blur}
      aria-label="Loose tags"
      placeholder={chosen.length === 0 ? 'forest, reeds' : ''}
      autocomplete="off"
    >
  </label>
  {#if focused && offered.length > 0}
    <!-- Without preventDefault the input loses focus, and the list is gone before the click. -->
    <div class="offered" role="presentation" onmousedown={(event) => event.preventDefault()}>
      {#each offered as { name, note } (name)}
        <button class={{ marked: name === marked }} tabindex="-1" onclick={() => add([name])}>
          {name} <span>{note}</span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .field {
    position: relative;
  }

  .box {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding: 5px;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: var(--menu);
    cursor: text;
  }

  .box:has(input:focus) {
    border-color: var(--text);
  }

  .tag {
    max-width: 100%;
    padding: 2px 2px 2px 9px;
    border-radius: var(--corner);
    background: var(--hover);
    overflow-wrap: anywhere;
  }

  .tag button {
    padding: 0 6px;
    border: 0;
    background: none;
    color: var(--quiet);
  }

  .tag button:hover:enabled {
    color: var(--text);
  }

  input {
    flex: 1;
    min-width: 90px;
    padding: 2px 4px;
    border: 0;
    outline: 0;
    background: none;
  }

  .offered {
    position: absolute;
    z-index: 1;
    top: calc(100% + 4px);
    left: 0;
    right: 0;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: var(--menu);
  }

  .offered button {
    display: flex;
    justify-content: space-between;
    gap: 10px;
    width: 100%;
    padding: 5px 10px;
    border: 0;
    background: none;
    text-align: left;
    overflow-wrap: anywhere;
  }

  .offered button:hover,
  .offered .marked {
    background: var(--hover);
  }

  .offered span {
    flex: none;
    color: var(--quiet);
    font-size: 0.87em;
  }
</style>
