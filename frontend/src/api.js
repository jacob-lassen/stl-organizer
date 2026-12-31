// Calls the app's API. An error is thrown with the API's message, and
// Toaster.svelte shows it, so pages don't handle errors themselves.
export async function api(method, path, body) {
  const response = await fetch(`/api/${path}`, { method, body: JSON.stringify(body) })
  if (!response.ok) throw new Error((await response.json()).error)
  if (response.status === 200) return response.json()
}
