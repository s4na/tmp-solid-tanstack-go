import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Link } from "@tanstack/solid-router";
import { useSession } from "./session";

export function AdminOnly(props: { children: JSX.Element }) {
  const session = useSession();
  return (
    <Show when={!session.isPending} fallback={<section>読み込み中…</section>}>
      <Show
        when={session.data?.authenticated}
        fallback={
          <section>
            <h1>管理者ログイン</h1>
            <p class="subtitle">記事を管理するにはログインしてください。</p>
            <Link to="/login" class="back">
              ログインへ →
            </Link>
          </section>
        }
      >
        {props.children}
      </Show>
    </Show>
  );
}
