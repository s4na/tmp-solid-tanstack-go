import { For, Show } from "solid-js";
import { useQuery } from "@tanstack/solid-query";
import { Link } from "@tanstack/solid-router";
import { request } from "../../lib/http";
import { useSession } from "../auth/session";
import { formatDate } from "./format";
import type { Post } from "./types";

export function Posts() {
  const session = useSession();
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
          <Show when={session.data?.authenticated}>
            <Link to="/posts/new">最初の記事を書く ↗</Link>
          </Show>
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
