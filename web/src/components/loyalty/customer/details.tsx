import { List, ListRow, ListTitle } from "@/components/ui/list";
import type { PublicProgram } from "@/lib/loyalty/customer";
import { customerWords } from "@/lib/loyalty/customer";

/** The terms, the contact and the links a brand wrote for its card. Nothing for one it left out. */
export function CardDetails({ program }: { program: PublicProgram }) {
  const words = customerWords[program.locale];
  const { terms, contact, links } = program.texts;
  return (
    <>
      {[
        { title: words.terms, text: terms },
        { title: words.contact, text: contact },
      ].map(
        ({ title, text }) =>
          text && (
            <section key={title}>
              <ListTitle>{title}</ListTitle>
              <p className="surface px-4 py-3.5 text-sm text-pretty break-words whitespace-pre-line">{text}</p>
            </section>
          ),
      )}
      {links.length > 0 && (
        <section>
          <ListTitle>{words.links}</ListTitle>
          <List>
            {links.map((link, i) => (
              <ListRow key={i} href={link.url} outside title={link.label} />
            ))}
          </List>
        </section>
      )}
    </>
  );
}
