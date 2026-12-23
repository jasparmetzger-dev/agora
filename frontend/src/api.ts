export interface FeedPost {
  ID: string;
  UserID: string;
  Title: string;
  Content: string;
  CreatedAt: string;
  Username: string;
}

export type Post = Omit<FeedPost, "Username">;

export interface User {
  Username: string;
  Email: string;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

const TOKEN_KEY = "agora.token";
const PASSWORD_PATH = "/profile/changepassword";

export class Api {
  /** Called when the server no longer accepts the stored token. */
  onSessionExpired = () => {};

  get signedIn(): boolean {
    return sessionStorage.getItem(TOKEN_KEY) !== null;
  }

  signOut(): void {
    sessionStorage.removeItem(TOKEN_KEY);
  }

  async login(username: string, password: string): Promise<void> {
    await this.authenticate("/login", { username, password });
  }

  async register(username: string, email: string, password: string): Promise<void> {
    await this.authenticate("/register", { username, email, password });
  }

  async feed(): Promise<FeedPost[]> {
    return (await this.json<{ posts: FeedPost[] }>("GET", "/feed")).posts;
  }

  async myPosts(): Promise<Post[]> {
    return (await this.json<{ posts: Post[] }>("GET", "/posts")).posts;
  }

  async createPost(form: FormData): Promise<void> {
    await this.request("POST", "/posts", form);
  }

  async updatePost(id: string, title: string, content: string): Promise<Post> {
    return (await this.json<{ post: Post }>("PATCH", `/posts/${id}`, { title, content })).post;
  }

  async deletePost(id: string): Promise<void> {
    await this.request("DELETE", `/posts/${id}`);
  }

  /** An address <video> can stream from without a header. It expires after a while. */
  async videoUrl(id: string): Promise<string> {
    return `/api${(await this.json<{ url: string }>("GET", `/posts/${id}/video/url`)).url}`;
  }

  async profile(): Promise<User> {
    return (await this.json<{ user: User }>("GET", "/profile")).user;
  }

  async updateProfile(username: string, email: string): Promise<void> {
    await this.request("PATCH", "/profile", { username, email });
  }

  async changePassword(old_password: string, new_password: string): Promise<void> {
    // This signs out every session, so the server sends a new token for this one.
    const { token } = await this.json<{ token: string }>("PATCH", PASSWORD_PATH, { old_password, new_password });
    sessionStorage.setItem(TOKEN_KEY, token);
  }

  private async authenticate(path: string, body: object): Promise<void> {
    const { token } = await this.json<{ token: string }>("POST", path, body);
    sessionStorage.setItem(TOKEN_KEY, token);
  }

  private async json<T>(method: string, path: string, body?: object): Promise<T> {
    return (await this.request(method, path, body)).json() as Promise<T>;
  }

  private async request(method: string, path: string, body?: object): Promise<Response> {
    const headers: Record<string, string> = {};
    const token = sessionStorage.getItem(TOKEN_KEY);
    if (token) headers.Authorization = `Bearer ${token}`;

    let payload: BodyInit | undefined;
    if (body instanceof FormData) {
      payload = body;
    } else if (body) {
      headers["Content-Type"] = "application/json";
      payload = JSON.stringify(body);
    }

    let res: Response;
    try {
      res = await fetch(`/api${path}`, { method, headers, body: payload });
    } catch {
      throw new ApiError(0, "Can't reach Agora. Check your connection and try again.");
    }
    if (res.ok) return res;

    const detail = (await res.json().catch(() => null)) as { error?: string } | null;
    // A wrong current password is also a 401, but the session is still good.
    if (res.status === 401 && token && path !== PASSWORD_PATH) {
      this.signOut();
      this.onSessionExpired();
      throw new ApiError(401, "Your session has expired. Sign in again.");
    }
    throw new ApiError(res.status, detail?.error ?? `The server answered with an error (${res.status}).`);
  }
}
