import { Suspense } from "react";
import { notFound } from "next/navigation";

import { ClientEditor } from "@/components/design/editor/client-editor";
import { getBrand } from "@/lib/brands/data";
import { designsRequest, type Design } from "@/lib/designs/api";
import { galleryRequest } from "@/lib/gallery/api";

export default function DesignEditorPage({ params }: PageProps<"/design/[brandId]/[designId]">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Editor params={params} />
    </Suspense>
  );
}

async function Editor({ params }: Pick<PageProps<"/design/[brandId]/[designId]">, "params">) {
  const { brandId, designId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The design could not be loaded");
  }
  const design = result.data;
  // A design opened under another brand's address is not shown.
  if (design.brand_id !== brand.id) notFound();

  // Only for the menu's wording, so a gallery that cannot be reached does not stop the editor.
  let published: boolean | null = null;
  if (allowed.edit) {
    const found = await galleryRequest(`/designs/${design.id}/template`, { token });
    if (found.ok) published = true;
    else if (found.error.code === "template_not_found") published = false;
  }

  return (
    <>
      <title>{`${design.name}, ${brand.name}, rlx media`}</title>
      {/*
        Next.js keeps a page mounted while it is hidden, so an editor left for
        the history page would come back with its old state. Keyed on the
        version, a restore (or any save made elsewhere) opens a fresh editor.
      */}
      <ClientEditor
        key={`${design.id}:${design.version}`}
        brand={{ id: brand.id, name: brand.name, has_logo: brand.has_logo, updated_at: brand.updated_at, colors: brand.colors, fonts: brand.fonts }}
        design={{
          id: design.id,
          name: design.name,
          width: design.width,
          height: design.height,
          version: design.version,
          document: design.document,
        }}
        readOnly={!allowed.edit}
        published={published}
      />
    </>
  );
}

function Placeholder() {
  return (
    <div className="flex h-dvh flex-col" aria-hidden="true">
      <div className="h-12 border-b" />
      <div className="flex flex-1 bg-muted/30" />
    </div>
  );
}
