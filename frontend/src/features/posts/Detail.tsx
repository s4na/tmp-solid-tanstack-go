import { Show } from "solid-js";
import { useMutation, useQuery, useQueryClient } from "@tanstack/solid-query";
import { Link, useNavigate, useParams } from "@tanstack/solid-router";
import { request } from "../../lib/http";
import { Comments } from "../comments/Comments";
import { useSession } from "../auth/session";
import { formatDate } from "./format";
import type { Post } from "./types";

export function Detail() {
  const params = useParams({ strict: false });
  const session = useSession();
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
            <Show when={session.data?.authenticated}>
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
            </Show>
            <Show when={remove.isError}>
              <p class="error">{remove.error?.message}</p>
            </Show>
            <div class="article-body">{item().body}</div>
            <Comments postId={String(item().id)} />
          </>
        )}
      </Show>
    </section>
  );
}
