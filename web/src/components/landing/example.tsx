"use client";

import { createContext, useContext, useState, type ReactNode } from "react";

import { Segmented } from "@/components/ui/segmented";

import { examples, type Example } from "./examples";

const Chosen = createContext<{ example: Example; choose: (id: Example["id"]) => void }>({ example: examples[0], choose: () => {} });

/** The example brand that everything under it is drawn with. */
export const useExample = () => useContext(Chosen).example;

export function ExampleBrand({ children }: { children: ReactNode }) {
  const [id, choose] = useState<Example["id"]>("northwind");
  return <Chosen value={{ example: examples.find((e) => e.id === id) ?? examples[0], choose }}>{children}</Chosen>;
}

/** Picks the brand. All that is made from it follows at once. */
export function ExampleChooser() {
  const { example, choose } = useContext(Chosen);
  return (
    <Segmented
      aria-label="Example brand"
      value={example.id}
      options={examples.map((e) => ({
        value: e.id,
        label: e.name,
        shown: (
          <>
            <span className="sm:hidden">{e.short}</span>
            <span className="max-sm:hidden">{e.name}</span>
          </>
        ),
      }))}
      onChange={choose}
      className="h-11 w-full max-w-md"
    />
  );
}
