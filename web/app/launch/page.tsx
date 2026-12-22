import { ParentLaunch } from "@/components/parent-launch"
import { loadCatalog } from "@/lib/projects"
export const metadata = {
  title: "Launch",
  description:
    "Add an image, name and ticker, then choose the token your market trades in.",
}
export default async function LaunchPage() {
  const catalog = await loadCatalog()
  const listed = (catalog?.projects ?? []).map(({ mint, name, symbol }) => ({
    mint,
    name,
    symbol,
  }))
  return <ParentLaunch listed={listed} />
}
