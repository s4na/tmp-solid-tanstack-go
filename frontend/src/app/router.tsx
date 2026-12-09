import {
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/solid-router";
import { Layout } from "./Layout";
import { Login } from "../features/auth/Login";
import { Posts } from "../features/posts/Posts";
import { Detail } from "../features/posts/Detail";
import { NewPost, EditPost } from "../features/posts/EditPost";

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
const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/login",
  component: Login,
});
export const router = createRouter({
  routeTree: rootRoute.addChildren([
    indexRoute,
    postsRoute,
    newRoute,
    detailRoute,
    editRoute,
    loginRoute,
  ]),
});
declare module "@tanstack/solid-router" {
  interface Register {
    router: typeof router;
  }
}
