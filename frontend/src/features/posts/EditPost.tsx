import { Show } from "solid-js";
import { useParams } from "@tanstack/solid-router";
import { useQuery } from "@tanstack/solid-query";
import { request } from "../../lib/http";
import { AdminOnly } from "../auth/AdminOnly";
import { Editor } from "./Editor";
import type { Post } from "./types";

export function NewPost() {
  return (
    <AdminOnly>
      <Editor />
    </AdminOnly>
  );
}
export function EditPost() {
  return (
    <AdminOnly>
      <EditPostContent />
    </AdminOnly>
  );
}
function EditPostContent() {
  const params = useParams({ strict: false });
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
