import { readURL } from "../../dom/failures";
import { readDecoded } from "../../dom/wire";
import * as Wire from "../../schemas/schemas.gen";

// The slots the composer's script creates at runtime, which no template
// draws: the editor it lays over the prompt field once a link is pasted, and
// a link's chip inside that editor. Other modules import these names instead
// of spelling them. Importing this module runs nothing.
export const EDITOR_SLOT = "chat-composer-editor";
export const LINK_SLOT = "chat-composer-link";
export const EDITOR = `[data-slot="${EDITOR_SLOT}"]`;
export const LINK = `[data-slot="${LINK_SLOT}"]`;

// linkURL is where a link goes as the chat writes links: one starting "www."
// is https, any other is read against base, and only an http or https address
// without credentials is a link. It is the one normaliser the page chip, the
// composer's link chips and a sent message's chips share.
export function linkURL(text: string, base: string): URL | undefined {
  const url = readURL(text.toLowerCase().startsWith("www.") ? "https://" + text : text, base);
  if (!url || (url.protocol !== "http:" && url.protocol !== "https:") || url.username || url.password) return undefined;
  return url;
}

export type LinkPreview = Wire.LinkPreviewOut;

// PREVIEW_TIMEOUT is how long a preview may take before its request is
// aborted: the label a chip already shows stays.
export const PREVIEW_TIMEOUT = 2000;

export type PreviewOptions = {
  // The operation a mismatched answer is reported under.
  operation: string;
  // Aborts the request with the view that asked.
  signal?: AbortSignal | undefined;
  // The chat's thread, for the server to say what the link is in it.
  thread?: string | undefined;
};

// previewLink asks the server what to call url, aborting after
// PREVIEW_TIMEOUT. It is undefined when the server has no answer or the
// request was aborted before its answer was read, and rejects as fetch does.
export async function previewLink(
  url: string,
  { operation, signal, thread }: PreviewOptions,
): Promise<LinkPreview | undefined> {
  const controller = new AbortController();
  const abort = (): void => controller.abort();
  if (signal?.aborted === true) abort();
  signal?.addEventListener("abort", abort, { once: true });
  const timeout = setTimeout(abort, PREVIEW_TIMEOUT);
  try {
    const query = new URLSearchParams(thread === undefined ? { url } : { thread, url });
    const response = await fetch("/codex/link-preview?" + query.toString(), { signal: controller.signal });
    if (!response.ok) return undefined;
    const answer: unknown = await response.json();
    if (controller.signal.aborted) return undefined;
    return readDecoded(Wire.LinkPreviewOut, { endpoint: "/codex/link-preview", operation }, answer);
  } finally {
    clearTimeout(timeout);
    signal?.removeEventListener("abort", abort);
  }
}
