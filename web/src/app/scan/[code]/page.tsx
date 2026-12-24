import { Suspense } from "react";

import { joinTeam } from "@/app/scan/actions";
import { ScanQrCodeIcon } from "@/components/icons";
import { JoinTeam } from "@/components/loyalty/join-team";

export default function JoinTeamPage({ params }: PageProps<"/scan/[code]">) {
  return (
    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col gap-10 px-5 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:justify-center">
      <title>Scan loyalty cards</title>
      <div className="flex flex-1 flex-col items-center justify-center text-center sm:flex-none">
        <span className="surface mb-8 flex size-24 items-center justify-center">
          <ScanQrCodeIcon className="size-12 text-link" />
        </span>
        <h1 className="text-3xl font-semibold text-balance">Scan loyalty cards with this phone</h1>
        <p className="mt-3 text-pretty text-muted-foreground">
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
