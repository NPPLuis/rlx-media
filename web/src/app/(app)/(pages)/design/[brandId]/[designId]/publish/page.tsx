import { Suspense } from "react";
import { notFound } from "next/navigation";

import { replaceTemplateContent, unpublishTemplate } from "@/app/gallery/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { DetailsForm, PublishForm } from "@/components/gallery/template-forms";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { List, ListGroup, ListItem, ListNote, ListRow } from "@/components/ui/list";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import { designsRequest, type Design } from "@/lib/designs/api";
import { galleryRequest, type TemplateDetail } from "@/lib/gallery/api";
import { formatTags, suggestCategory } from "@/lib/gallery/publishing";
import { imageCount, previewScene, templatePath } from "@/lib/gallery/templates";

export default function PublishPage({ params }: PageProps<"/design/[brandId]/[designId]/publish">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-10">
          <HeaderPlaceholder />
          <div className="grid items-start gap-10 xl:grid-cols-2">
            <Skeleton aria-hidden="true" className="aspect-4/3 w-full rounded-2xl" />
            <ListPlaceholder rows={4} />
          </div>
        </div>
      }
    >
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/design/[brandId]/[designId]/publish">, "params">) {
  const { brandId, designId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The design could not be loaded");
  }
  const design = result.data;
  if (design.brand_id !== brand.id) notFound();

  // The template published from this design, if there is one, with its document.
  const found = await galleryRequest<{ id: string }>(`/designs/${design.id}/template`, { token });
  if (!found.ok && found.error.code !== "template_not_found") throw new Error("The gallery could not be reached");
  let template: TemplateDetail | null = null;
  if (found.ok) {
    const read = await galleryRequest<TemplateDetail>(`/templates/${found.data.id}`, { token });
    if (!read.ok && read.status !== 404) throw new Error("The gallery could not be reached");
    if (read.ok) template = read.data;
  }

  const shown = template ?? { document: design.document, width: design.width, height: design.height };
  const images = imageCount(shown.document);
  const scene = previewScene(shown.document, shown.width, shown.height);
  const brandFonts = scene.nodes.some((node) => node.type === "text" && node.brandFont !== undefined);
  const editor = `/design/${brand.id}/${design.id}`;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Publish ${design.name}, ${brand.name}, rlx media`}</title>
      <PageHeader
        title={template ? "In the gallery" : "Publish to the gallery"}
        description={
          template
            ? "A template that anyone can find in the gallery, also without an account"
            : "Share this design as a template. Anyone can find it in the gallery, and members can copy it into their brands"
        }
        back={{ href: editor, label: design.name }}
      />

      <div className="grid items-start gap-x-10 gap-y-11 xl:grid-cols-2">
        <figure className="flex flex-col gap-3">
          <TemplatePreview scene={scene} width={shown.width} height={shown.height} />
          <figcaption className="px-1 text-xs text-pretty text-muted-foreground">
            {template ? "The template as the gallery shows it" : "The design as it is saved now, as the gallery will show it"}
            {images > 0 &&
              `. ${images === 1 ? "Its image" : `Its ${images} images`} from ${brand.name}'s files ${images === 1 ? "shows" : "show"} as a gray box, since the files are open only to the brand's people`}
            {brandFonts && ". Texts in a brand font show in their fallback font, since the font files are open only to the brand's people"}
          </figcaption>
        </figure>

        {!allowed.edit ? (
          <div>
            <p className="text-sm text-muted-foreground">Only the owner and the editors of {brand.name} publish its designs</p>
            {template && (
              <List className="mt-5">
                <ListRow title="View in the gallery" href={templatePath(template.id)} />
              </List>
            )}
          </div>
        ) : !template ? (
          <PublishForm
            brandId={brand.id}
            designId={design.id}
            defaults={{ title: design.name.slice(0, 100), description: "", category: suggestCategory(design.width, design.height), tags: "" }}
          />
        ) : (
          <Published template={template} designId={design.id} />
        )}
      </div>
    </div>
  );
}

const count = (n: number, one: string, many: string) => `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;

function Published({ template, designId }: { template: TemplateDetail; designId: string }) {
  return (
    <div className="flex flex-col gap-11">
      <List>
        <ListRow title="Published" value={formatDate(template.published_at)} />
        <ListRow title="Likes and copies" value={`${count(template.likes_count, "like", "likes")}, ${count(template.copies_count, "copy", "copies")}`} />
        <ListRow title="View in the gallery" href={templatePath(template.id)} />
      </List>

      <ListGroup title="Details">
        <DetailsForm
          templateId={template.id}
          version={template.updated_at}
          defaults={{ title: template.title, description: template.description, category: template.category, tags: formatTags(template.tags) }}
        />
      </ListGroup>

      <ListGroup title="Content">
        <List>
          <ListItem>
            <ConfirmButton
              row
              harmless
              title="Replace the content"
              description="The template takes the design's size and content as they are saved now. Likes and copies stay"
              confirm="Replace content"
              action={replaceTemplateContent.bind(null, designId)}
            >
              Replace with the current design
            </ConfirmButton>
          </ListItem>
        </List>
        <ListNote>
          The template keeps the design as it was when it was published or last replaced. Later changes stay out of the gallery until you replace the content
        </ListNote>
      </ListGroup>

      <ListGroup>
        <List>
          <ListItem>
            <ConfirmButton
              row
              title={`Unpublish ${template.title}`}
              description="The template and its likes are deleted from the gallery. The design itself stays. This cannot be undone"
              confirm="Unpublish"
              action={unpublishTemplate.bind(null, template.id, "design")}
            >
              Unpublish
            </ConfirmButton>
          </ListItem>
        </List>
        <ListNote>Takes the template out of the gallery with its likes. Copies already made stay in their brands</ListNote>
      </ListGroup>
    </div>
  );
}
