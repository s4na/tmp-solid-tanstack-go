import { createSignal, For, Show } from "solid-js";
import { render } from "@solidjs/web";
import {
  QueryClient,
  QueryClientProvider,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/solid-query";
import {
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  Outlet,
  RouterProvider,
  useNavigate,
} from "@tanstack/solid-router";
import "./style.css";

type Post = {
  id: number;
  title: string;
  body: string;
  createdAt: string;
  updatedAt: string;
};
type PostInput = { title: string; body: string };
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
  });
  if (!res.ok)
    throw new Error((await res.text()).trim() || "通信に失敗しました");
  return res.status === 204 ? (undefined as T) : (res.json() as Promise<T>);
}
const client = new QueryClient();
const formatDate = (date: string) =>
  new Intl.DateTimeFormat("ja-JP", {
    year: "numeric",
    month: "short",
    day: "numeric",
  }).format(new Date(date));
function Layout() {
  return (
    <main>
      <header>
        <Link to="/posts" class="brand">
          NOTE<span> / a small blog</span>
        </Link>
        <Link to="/posts/new" class="header-link">
          記事を書く <span>↗</span>
        </Link>
      </header>
      <Outlet />
      <footer>
        NOTE <span>— thoughts, collected.</span>
      </footer>
    </main>
  );
}
function Posts() {
  const posts = useQuery(() => ({
    queryKey: ["posts"],
    queryFn: () => request<Post[]>("/api/posts"),
  }));
  return (
    <section>
      <div class="eyebrow">A PLACE FOR IDEAS</div>
      <div class="hero">
        <div>
          <h1>
            思いついたことを、
            <br />
            ことばに。
          </h1>
          <p class="subtitle">日々の発見や、あとで読み返したいことをここに。</p>
        </div>
        <span class="hero-mark">✳</span>
      </div>
      <div class="list-heading">
        <h2>記事一覧</h2>
        <span>{posts.data?.length ?? 0} STORIES</span>
      </div>
      <Show when={posts.isPending}>
        <p>読み込み中…</p>
      </Show>
      <Show when={posts.isError}>
        <p class="error">{posts.error?.message}</p>
      </Show>
      <Show when={posts.data?.length === 0}>
        <div class="empty">
          <p>まだ記事はありません。</p>
          <Link to="/posts/new">最初の記事を書く ↗</Link>
        </div>
      </Show>
      <div class="posts">
        <For each={posts.data}>
          {(post) => (
            <article>
              <div class="post-meta">
                {formatDate(post.createdAt)} <span>·</span> STORY{" "}
                {String(post.id).padStart(2, "0")}
              </div>
              <Link
                to="/posts/$id"
                params={{ id: String(post.id) }}
                class="post-title"
              >
                {post.title} <span>↗</span>
              </Link>
              <p>{post.body}</p>
            </article>
          )}
        </For>
      </div>
    </section>
  );
}
function Detail() {
  const params = detailRoute.useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const post = useQuery(() => ({
    queryKey: ["posts", params().id],
    queryFn: () => request<Post>(`/api/posts/${params().id}`),
  }));
  const remove = useMutation(() => ({
    mutationFn: (id: string) =>
      request<void>(`/api/posts/${id}`, { method: "DELETE" }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["posts"] });
      void navigate({ to: "/posts" });
    },
  }));
  return (
    <section>
      <Link to="/posts" class="back">
        ← 記事一覧へ
      </Link>
      <Show when={post.isPending}>
        <p>読み込み中…</p>
      </Show>
      <Show when={post.isError}>
        <p class="error">{post.error?.message}</p>
      </Show>
      <Show when={post.data}>
        {(item) => (
          <>
            <div class="eyebrow">
              {formatDate(item().createdAt)} / STORY{" "}
              {String(item().id).padStart(2, "0")}
            </div>
            <h1 class="detail-title">{item().title}</h1>
            <div class="detail-actions">
              <Link to="/posts/$id/edit" params={{ id: String(item().id) }}>
                編集する ↗
              </Link>
              <button
                class="delete"
                disabled={remove.isPending}
                onClick={() => {
                  if (window.confirm("この記事を削除しますか？"))
                    remove.mutate(String(item().id));
                }}
              >
                削除する
              </button>
            </div>
            <Show when={remove.isError}>
              <p class="error">{remove.error?.message}</p>
            </Show>
            <div class="article-body">{item().body}</div>
          </>
        )}
      </Show>
    </section>
  );
}
function Editor(props: { post?: Post }) {
  const [title, setTitle] = createSignal(() => props.post?.title ?? "");
  const [body, setBody] = createSignal(() => props.post?.body ?? "");
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const save = useMutation(() => ({
    mutationFn: (value: PostInput) =>
      request<Post>(props.post ? `/api/posts/${props.post.id}` : "/api/posts", {
        method: props.post ? "PUT" : "POST",
        body: JSON.stringify(value),
      }),
    onSuccess: (post) => {
      void queryClient.invalidateQueries({ queryKey: ["posts"] });
      void navigate({ to: "/posts/$id", params: { id: String(post.id) } });
    },
  }));
  return (
    <section>
      <Link to="/posts" class="back">
        ← 記事一覧へ
      </Link>
      <div class="eyebrow">
        {props.post ? "EDIT YOUR STORY" : "WRITE YOUR STORY"}
      </div>
      <h1>{props.post ? "記事を編集" : "新しい記事"}</h1>
      <p class="subtitle">あなたのことばで、自由に書いてみましょう。</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const value = { title: title().trim(), body: body().trim() };
          if (value.title && value.body) save.mutate(value);
        }}
      >
        <label for="title">タイトル</label>
        <input
          id="title"
          value={title()}
          onInput={(e) => setTitle(e.currentTarget.value)}
          placeholder="記事のタイトル"
          maxlength="200"
          required
        />
        <label for="body">本文</label>
        <textarea
          id="body"
          value={body()}
          onInput={(e) => setBody(e.currentTarget.value)}
          placeholder="ここに本文を書きます"
          rows="12"
          required
        />
        <Show when={save.isError}>
          <p class="error">{save.error?.message}</p>
        </Show>
        <button
          class="primary"
          disabled={save.isPending || !title().trim() || !body().trim()}
        >
          {save.isPending ? "保存中…" : "保存する ↗"}
        </button>
      </form>
    </section>
  );
}
function NewPost() {
  return <Editor />;
}
function EditPost() {
  const params = editRoute.useParams();
  const post = useQuery(() => ({
    queryKey: ["posts", params().id],
    queryFn: () => request<Post>(`/api/posts/${params().id}`),
  }));
  return (
    <>
      <Show when={post.isPending}>
        <section>読み込み中…</section>
      </Show>
      <Show when={post.isError}>
        <section class="error">{post.error?.message}</section>
      </Show>
      <Show when={post.data}>{(item) => <Editor post={item()} />}</Show>
    </>
  );
}
const rootRoute = createRootRoute({ component: Layout });
const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: Posts,
});
const postsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/posts",
  component: Posts,
});
const newRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/posts/new",
  component: NewPost,
});
const detailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/posts/$id",
  component: Detail,
});
const editRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/posts/$id/edit",
  component: EditPost,
});
const router = createRouter({
  routeTree: rootRoute.addChildren([
    indexRoute,
    postsRoute,
    newRoute,
    detailRoute,
    editRoute,
  ]),
});
declare module "@tanstack/solid-router" {
  interface Register {
    router: typeof router;
  }
}
render(
  () => (
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  ),
  document.getElementById("root")!,
);
