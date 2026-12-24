import { Suspense } from "react";

import { joinTeam } from "@/app/scan/actions";
import { JoinTeam } from "@/components/loyalty/join-team";

export default function JoinTeamPage({ params }: PageProps<"/scan/[code]">) {
  return (
    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col gap-8 px-6 py-12">
      <title>Scan loyalty cards</title>
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Scan loyalty cards with this phone</h1>
        <p className="mt-2 text-pretty text-muted-foreground">
          You can add stamps and give rewards here, without an account. The link works once, so use the phone that will do the scanning
        </p>
      </div>
      <Suspense>
        <Join params={params} />
      </Suspense>
    </main>
  );
}

async function Join({ params }: Pick<PageProps<"/scan/[code]">, "params">) {
  const { code } = await params;
  return <JoinTeam action={joinTeam.bind(null, code)} />;
}
