// Loads what the template cards draw. A listing has no documents, so each
// card's template is read on its own, in parallel, on the web server.

import type { Scene } from "@/lib/design/scene";

import { galleryRead, type Template, type TemplateDetail } from "./api";
import { previewScene } from "./templates";

/** Documents larger than this are not sent to the browser for a thumbnail. */
export const MAX_PREVIEW_CHARS = 256 * 1024;

export type CardTemplate = Template & { scene: Scene | null };

export async function withPreviews(templates: Template[], token: string | undefined): Promise<CardTemplate[]> {
  return Promise.all(
    templates.map(async (template) => {
      const result = await galleryRead<TemplateDetail>(`/templates/${template.id}`, token);
      if (!result.ok || JSON.stringify(result.data.document).length > MAX_PREVIEW_CHARS) {
        return { ...template, scene: null };
      }
      return { ...template, scene: previewScene(result.data.document, template.width, template.height) };
    }),
  );
}
