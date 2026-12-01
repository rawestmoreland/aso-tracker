import { Check, ClipboardCopy } from "lucide-react";
import { useEffect, useState } from "react";
import { Button } from "#/components/ui/button";

/**
 * Copies the report's stored Markdown (all figures plus the full keyword
 * table), ready to paste into an LLM, e.g. to plan metadata changes.
 */
export function CopyMarkdown({ markdown }: { markdown: string }) {
	const [state, setState] = useState<"idle" | "copied" | "failed">("idle");

	useEffect(() => {
		if (state === "idle") return;
		const t = setTimeout(() => setState("idle"), 2000);
		return () => clearTimeout(t);
	}, [state]);

	async function copy() {
		try {
			await navigator.clipboard.writeText(markdown);
			setState("copied");
		} catch {
			setState("failed");
		}
	}

	return (
		<Button variant="outline" size="sm" onClick={copy} aria-live="polite">
			{state === "copied" ? <Check /> : <ClipboardCopy />}
			{state === "copied"
				? "Copied"
				: state === "failed"
					? "Couldn't copy"
					: "Copy Markdown"}
		</Button>
	);
}
