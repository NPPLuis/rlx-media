import { Suspense } from "react";
import { notFound } from "next/navigation";

import { EditorPlaceholder } from "@/components/editor/editor-placeholder";
import { ClientVideoEditor } from "@/components/video/editor/client-editor";
import { getBrand } from "@/lib/brands/data";
import { readMedia, videoRequest, type Project } from "@/lib/video/api";

export default function VideoEditorPage({ params }: PageProps<"/video/[brandId]/[projectId]">) {
  return (
    <Suspense fallback={<EditorPlaceholder timeline />}>
      <Editor params={params} />
    </Suspense>
  );
}

async function Editor({ params }: Pick<PageProps<"/video/[brandId]/[projectId]">, "params">) {
  const { brandId, projectId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const [result, media] = await Promise.all([
    videoRequest<Project>(`/projects/${encodeURIComponent(projectId)}`, { token }),
    readMedia(brand.id, token),
  ]);
  if (!result.ok) {
    if (result.status === 404 || result.status === 400) notFound();
    throw new Error("The video could not be loaded");
  }
  const project = result.data;
  // A project opened under another brand's address is not shown.
  if (project.brand_id !== brand.id) notFound();

  return (
    <>
      <title>{`${project.name}, ${brand.name}, rlx media`}</title>
      {/*
        Next.js keeps a page mounted while it is hidden, so an editor left for
        the history page would come back with its old state. Keyed on the
        version, a restore (or any save made elsewhere) opens a fresh editor.
      */}
      <ClientVideoEditor
        key={`${project.id}:${project.version}`}
        brand={{ id: brand.id, name: brand.name, has_logo: brand.has_logo, updated_at: brand.updated_at, colors: brand.colors }}
        project={{
          id: project.id,
          name: project.name,
          width: project.width,
          height: project.height,
          fps: project.fps,
          version: project.version,
          document: project.document,
        }}
        media={media}
        readOnly={!allowed.edit}
      />
    </>
  );
}
