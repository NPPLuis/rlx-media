import { Suspense } from "react";
import { notFound } from "next/navigation";

import { ClientEditor } from "@/components/design/editor/client-editor";
import { getBrand } from "@/lib/brands/data";
import { designsRequest, type Design } from "@/lib/designs/api";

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

  return (
    <>
      <title>{`${design.name}, ${brand.name}, rlx media`}</title>
      <ClientEditor
        key={design.id}
        brand={{ id: brand.id, name: brand.name, has_logo: brand.has_logo, updated_at: brand.updated_at, colors: brand.colors }}
        design={{
          id: design.id,
          name: design.name,
          width: design.width,
          height: design.height,
          version: design.version,
          document: design.document,
        }}
        readOnly={!allowed.edit}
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
