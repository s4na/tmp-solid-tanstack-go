import { createSignal, For, Show } from 'solid-js'
import { render } from '@solidjs/web'
import { QueryClient, QueryClientProvider, useMutation, useQuery, useQueryClient } from '@tanstack/solid-query'
import { createRootRoute, createRoute, createRouter, Link, Outlet, RouterProvider } from '@tanstack/solid-router'
import './style.css'

type Task = { id: number; title: string; completed: boolean }
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { ...init, headers: { 'Content-Type': 'application/json', ...init?.headers } })
  if (!res.ok) throw new Error((await res.text()).trim() || '通信に失敗しました')
  return res.json() as Promise<T>
}
const client = new QueryClient()
function Layout() { return <main><header><Link to="/" class="brand">TASKS <span> / solid × tanstack × go</span></Link></header><Outlet /></main> }
function Tasks() {
  const [title, setTitle] = createSignal('')
  const queryClient = useQueryClient()
  const tasks = useQuery(() => ({ queryKey: ['tasks'], queryFn: () => request<Task[]>('/api/tasks') }))
  const create = useMutation(() => ({ mutationFn: (value: string) => request<Task>('/api/tasks', { method: 'POST', body: JSON.stringify({ title: value }) }), onSuccess: () => { setTitle(''); void queryClient.invalidateQueries({ queryKey: ['tasks'] }) } }))
  const toggle = useMutation(() => ({ mutationFn: (task: Task) => request<Task>(`/api/tasks/${task.id}`, { method: 'PATCH', body: JSON.stringify({ completed: !task.completed }) }), onSuccess: () => { void queryClient.invalidateQueries({ queryKey: ['tasks'] }) } }))
  return <section><div class="eyebrow">YOUR WORKSPACE</div><h1>小さな一歩を、<br/>ここから。</h1><p class="subtitle">やることを書き出して、ひとつずつ進めましょう。</p><form onSubmit={e => { e.preventDefault(); const value = title().trim(); if (value) create.mutate(value) }}><label class="sr-only" for="task-title">新しいタスク</label><input id="task-title" value={title()} onInput={e => setTitle(e.currentTarget.value)} placeholder="新しいタスクを入力" maxlength="200"/><button disabled={create.isPending || !title().trim()}>追加 <span>↗</span></button></form><Show when={create.isError}><p class="error">{create.error?.message}</p></Show><div class="list-heading"><h2>タスク一覧</h2><span>{tasks.data?.length ?? 0} TASKS</span></div><Show when={tasks.isPending}><p>読み込み中…</p></Show><Show when={tasks.isError}><p class="error">{tasks.error?.message}</p></Show><Show when={toggle.isError}><p class="error">{toggle.error?.message}</p></Show><Show when={tasks.data?.length === 0}><p class="empty">まだタスクはありません。最初のひとつを追加しましょう。</p></Show><ul><For each={tasks.data}>{task => <li><label class="check"><input type="checkbox" checked={task.completed} disabled={toggle.isPending} onChange={e => { e.currentTarget.checked = task.completed; toggle.mutate(task) }}/><span class="sr-only">{task.title} を完了にする</span></label><Link to="/tasks/$id" params={{ id: String(task.id) }} class={task.completed ? 'done' : ''}>{task.title}</Link><span class="arrow">↗</span></li>}</For></ul></section>
}
function Detail() { const params = detailRoute.useParams(); const task = useQuery(() => ({ queryKey: ['tasks', params().id], queryFn: () => request<Task>(`/api/tasks/${params().id}`) })); return <section><Link to="/" class="back">← タスク一覧へ</Link><div class="eyebrow">TASK DETAIL</div><Show when={task.isPending}><p>読み込み中…</p></Show><Show when={task.isError}><p class="error">{task.error?.message}</p></Show><Show when={task.data}>{item => <><h1>{item().title}</h1><p class="status">{item().completed ? '● 完了' : '○ 未完了'}</p></>}</Show></section> }
const rootRoute = createRootRoute({ component: Layout })
const indexRoute = createRoute({ getParentRoute: () => rootRoute, path: '/', component: Tasks })
const detailRoute = createRoute({ getParentRoute: () => rootRoute, path: '/tasks/$id', component: Detail })
const router = createRouter({ routeTree: rootRoute.addChildren([indexRoute, detailRoute]) })
declare module '@tanstack/solid-router' { interface Register { router: typeof router } }
render(() => <QueryClientProvider client={client}><RouterProvider router={router} /></QueryClientProvider>, document.getElementById('root')!)
