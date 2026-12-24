import type { PublicProgram } from "@/lib/loyalty/customer";
import { customerWords } from "@/lib/loyalty/customer";

/** The terms, the contact and the links a brand wrote for its card. Nothing for one it left out. */
export function CardDetails({ program }: { program: PublicProgram }) {
  const words = customerWords[program.locale];
  const { terms, contact, links } = program.texts;
  const heading = "font-medium";
  const body = "mt-1 text-sm text-pretty break-words whitespace-pre-line text-muted-foreground";
  return (
    <>
      {terms && (
        <section>
          <h2 className={heading}>{words.terms}</h2>
          <p className={body}>{terms}</p>
        </section>
      )}
      {contact && (
        <section>
          <h2 className={heading}>{words.contact}</h2>
          <p className={body}>{contact}</p>
        </section>
      )}
      {links.length > 0 && (
        <section>
          <h2 className={heading}>{words.links}</h2>
          <ul className="mt-1 flex flex-col gap-1 text-sm">
            {links.map((link, i) => (
              <li key={i}>
                <a href={link.url} target="_blank" rel="noopener noreferrer" className="underline underline-offset-4">
                  {link.label}
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}
