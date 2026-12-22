"use client"
import { ReviewMismatch, checkWalletReply } from "@/lib/wallet-review"
import { Spinner } from "./progress"
import {
  useState,
  useCallback,
  useEffect,
  useRef,
  createContext,
  useContext,
  type ReactNode,
} from "react"
import { Wallet as Icon, X, ChevronRight } from "lucide-react"
import {
  ConnectionProvider,
  UnifiedWalletProvider,
  useUnifiedWallet,
  useUnifiedWalletContext,
  type Adapter,
} from "@/build/jupiter-devnet"
import { Button } from "./ui/button"
import { CopyAddress } from "./project-row"
import {
  short,
  base58,
  rpc,
  checkSigners,
  devnetRPC,
  verifyDevnet,
} from "@/lib/chain"
import { sol } from "@/lib/projects"

const chain = "solana:devnet"
const config = {
  env: "devnet" as const,
  theme: "dark" as const,
  autoConnect: true,
  metadata: {
    name: "Canon",
    description: "Canon",
    url: typeof window === "undefined" ? "" : window.location.origin,
    iconUrls: [],
  },
}
const wallets: Adapter[] = []
const commitment = { commitment: "confirmed" as const }
type Session = {
  address: string
  open: () => void
  sign: (text: string) => Promise<string>
  send: (
    tx: Uint8Array,
    extra?: string,
    reviewedFee?: string,
    beforeSend?: (signature: string) => void
  ) => Promise<string>
  // True while the wallet has a request open. cancel stops waiting for it.
  waiting: boolean
  cancel: () => void
  balance: string
  refreshBalance: () => void
}
const Context = createContext<Session | null>(null)
export const useWallet = () => useContext(Context)!
export function WalletProvider({ children }: { children: ReactNode }) {
  return (
    <ConnectionProvider endpoint={devnetRPC} config={commitment}>
      <UnifiedWalletProvider
        wallets={wallets}
        config={config}
        localStorageKey="canon.devnet.wallet"
      >
        <SessionProvider>{children}</SessionProvider>
      </UnifiedWalletProvider>
    </ConnectionProvider>
  )
}

function devnetAccount(adapter: Adapter | undefined, key: string) {
  if (
    !adapter ||
    !("standard" in adapter) ||
    !adapter.wallet.chains.includes(chain) ||
    adapter.publicKey?.toBase58() !== key
  )
    return
  const account = adapter.wallet.accounts.find(
    (a) => a.address === key && a.chains.includes(chain)
  )
  if (account) return { account, wallet: adapter.wallet }
}

function SessionProvider({ children }: { children: ReactNode }) {
  const {
    wallet,
    wallets: choices,
    publicKey,
    connected,
    disconnect,
    signMessage,
  } = useUnifiedWallet()
  const { handleConnectClick } = useUnifiedWalletContext()
  const [showList, setShowList] = useState(false)
  const available = choices.filter(
    ({ adapter }) =>
      "standard" in adapter &&
      adapter.wallet.chains.includes(chain) &&
      "solana:signTransaction" in adapter.wallet.features
  )
  const feeDialog = useRef<HTMLDialogElement>(null)
  const [fee, setFee] = useState({ increase: "", total: "" })
  function approveFee(increase: bigint, total: bigint) {
    const dialog = feeDialog.current
    if (!dialog || dialog.open) return Promise.resolve(false)
    setFee({ increase: sol(String(increase)), total: sol(String(total)) })
    dialog.returnValue = ""
    dialog.showModal()
    return new Promise<boolean>((resolve) =>
      dialog.addEventListener(
        "close",
        () => resolve(dialog.returnValue === "send"),
        { once: true }
      )
    )
  }
  const picker = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    if (showList) picker.current?.showModal()
  }, [showList])

  const adapter = wallet?.adapter,
    key = publicKey?.toBase58() ?? ""
  const [verified, setVerified] = useState("")
  const [error, setError] = useState("")
  const [funds, setFunds] = useState({ key: "", text: "" })
  const dialog = useRef<HTMLDialogElement>(null)
  const address =
    connected && key === verified && devnetAccount(adapter, key) ? key : ""
  const balance = address && funds.key === address ? funds.text : ""
  useEffect(() => {
    let live = true
    if (!connected || !key) return
    async function check() {
      try {
        if (!devnetAccount(adapter, key))
          throw Error("Switch to the supported network and reconnect.")
        await verifyDevnet()
        if (!live) return
        setVerified(key)
        setError("")
        const text = await rpc<{ value: number }>("getBalance", [key])
          .then((r) => sol(String(r.value)) + " SOL")
          .catch(() => "Balance unavailable")
        if (live) setFunds({ key, text })
      } catch (e) {
        if (!live) return
        setError(e instanceof Error ? e.message : "Network unavailable.")
        await disconnect()
      }
    }
    void check()
    return () => {
      live = false
    }
  }, [connected, key, adapter, disconnect])
  function open() {
    setError("")
    if (!address) {
      setShowList(true)
      return
    }
    dialog.current?.showModal()
    refreshBalance()
  }
  const refreshBalance = useCallback(() => {
    if (!address) return
    void rpc<{ value: number }>("getBalance", [
      address,
      { commitment: "confirmed" },
    ])
      .then((r) =>
        setFunds({ key: address, text: sol(String(r.value)) + " SOL" })
      )
      .catch(() => setFunds({ key: address, text: "Balance unavailable" }))
  }, [address, setFunds])
  function current() {
    const session = devnetAccount(adapter, address)
    if (!address || !session)
      throw Error("Wallet account changed. Reconnect to continue.")
    return session
  }
  async function sign(text: string) {
    if (!signMessage) throw Error("This wallet cannot sign messages.")
    await verifyDevnet()
    current()
    const sig = await signMessage(new TextEncoder().encode(text))
    current()
    return base58(sig)
  }
  const giveUp = useRef<() => void>(undefined)
  const [waiting, setWaiting] = useState(false)
  const cancel = () => giveUp.current?.()
  async function send(
    raw: Uint8Array,
    extra?: string,
    reviewedFee?: string,
    beforeSend?: (signature: string) => void
  ) {
    checkSigners(raw, extra ? [address, extra] : [address])
    await verifyDevnet()
    const { account, wallet } = current()
    // Request a signature only. Canon submits the exact signed bytes to Devnet.
    if (
      !("solana:signTransaction" in wallet.features) ||
      !account.features.includes("solana:signTransaction")
    )
      throw Error("Choose a wallet that supports transaction signing.")
    const signer = wallet.features["solana:signTransaction"]
    // Some wallets never answer when their window is closed or hidden. Once
    // this gives up, a late signature is dropped and never submitted.
    const [result] = await new Promise<
      Awaited<ReturnType<typeof signer.signTransaction>>
    >((resolve, reject) => {
      const stop = (reason: string) => reject(new ReviewMismatch(reason))
      const timer = setTimeout(
        () => stop("Your wallet didn’t answer. Open it, then try again."),
        75000
      )
      giveUp.current = () => stop("You cancelled it.")
      setWaiting(true)
      signer
        .signTransaction({ account, chain, transaction: raw.slice() })
        .then(resolve, reject)
        .finally(() => clearTimeout(timer))
    }).finally(() => {
      giveUp.current = undefined
      setWaiting(false)
    })
    current()
    const signed = result.signedTransaction.slice()
    const modified = checkWalletReply(raw, signed)
    if (modified) {
      if (!reviewedFee) throw new ReviewMismatch("Unexpected fee change.")
      await verifyDevnet()
      const { value } = await rpc<{ value: number | null }>(
        "getFeeForMessage",
        [btoa(String.fromCharCode(...modified)), { commitment: "confirmed" }]
      )
      if (value === null || !Number.isSafeInteger(value) || value < 0)
        throw new ReviewMismatch(
          "Fee unavailable or quote expired. Review again."
        )
      const total = BigInt(value)
      const increase = total - BigInt(reviewedFee)
      if (increase > BigInt(200000) && !(await approveFee(increase, total)))
        throw new ReviewMismatch("Priority fee declined.")
    }
    await verifyDevnet()
    current()
    const id = base58(signed.slice(1, 65))
    beforeSend?.(id)
    const sent = await rpc<string>("sendTransaction", [
      btoa(String.fromCharCode(...signed)),
      {
        encoding: "base64",
        preflightCommitment: "confirmed",
        skipPreflight: false,
      },
    ])
    if (sent !== id) throw Error("Transaction signature mismatch.")
    return id
  }
  return (
    <Context.Provider
      value={{
        address,
        open,
        sign,
        send,
        balance,
        refreshBalance,
        waiting,
        cancel,
      }}
    >
      {error && (
        <div
          role="alert"
          className="shell flex items-center justify-between py-3 text-destructive"
        >
          {error}
          <button aria-label="Dismiss" onClick={() => setError("")}>
            <X />
          </button>
        </div>
      )}
      {children}
      <dialog
        ref={feeDialog}
        className="canon-picker"
        aria-labelledby="fee-title"
      >
        <form method="dialog" className="space-y-5 p-6">
          <h2 id="fee-title" className="text-xl font-semibold">
            Approve higher fee?
          </h2>
          <p>Your wallet added {fee.increase} SOL in priority fees.</p>
          <div className="fact">
            Total network fee <strong>{fee.total} SOL</strong>
          </div>
          <div className="flex gap-3">
            <Button type="submit" variant="outline" value="cancel">
              Cancel
            </Button>
            <Button type="submit" value="send">
              Send transaction
            </Button>
          </div>
        </form>
      </dialog>
      {showList && (
        <dialog
          ref={picker}
          aria-labelledby="picker-title"
          className="canon-picker"
          onClose={() => setShowList(false)}
          onClick={(e) => {
            if (e.target === e.currentTarget) picker.current?.close()
          }}
        >
          <div className="p-5">
            <div className="mb-4 flex items-center justify-between">
              <h2
                id="picker-title"
                className="text-xl font-semibold tracking-tight"
              >
                Connect wallet
              </h2>
              <button
                aria-label="Close"
                className="grid size-11 place-items-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
                onClick={() => picker.current?.close()}
              >
                <X size={19} />
              </button>
            </div>
            {available.length ? (
              available.map(({ adapter: a }) => (
                <button
                  type="button"
                  key={a.name}
                  className="wallet-choice"
                  onClick={(e) => {
                    picker.current?.close()
                    void handleConnectClick(e, a)
                  }}
                >
                  <span
                    aria-hidden
                    className="size-8 shrink-0 rounded-md bg-contain bg-center bg-no-repeat"
                    style={{
                      backgroundImage: a.icon.startsWith("data:image/")
                        ? "url(" + JSON.stringify(a.icon) + ")"
                        : "none",
                    }}
                  />
                  <span className="truncate">{a.name}</span>
                  <ChevronRight
                    className="ml-auto text-muted-foreground"
                    size={17}
                  />
                </button>
              ))
            ) : (
              <p className="py-3 text-sm text-muted-foreground">
                No compatible wallet found. Enable your browser extension or
                open Canon in your wallet’s browser.
              </p>
            )}
          </div>
        </dialog>
      )}
      {address && (
        <dialog
          ref={dialog}
          aria-labelledby="wallet-title"
          className="canon-picker"
          onClick={(e) => {
            if (e.target === e.currentTarget) dialog.current?.close()
          }}
        >
          <div className="p-5">
            <div className="flex items-center gap-3">
              <span
                aria-hidden
                className="size-8 shrink-0 rounded-md bg-contain bg-center bg-no-repeat"
                style={{
                  backgroundImage: adapter?.icon.startsWith("data:image/")
                    ? "url(" + JSON.stringify(adapter.icon) + ")"
                    : "none",
                }}
              />
              <h2
                id="wallet-title"
                className="truncate text-xl font-semibold tracking-tight"
              >
                {adapter?.name}
              </h2>
              <button
                type="button"
                aria-label="Close"
                className="ml-auto grid size-11 place-items-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
                onClick={() => dialog.current?.close()}
              >
                <X size={19} />
              </button>
            </div>
            <dl className="mt-4 border-y py-2 text-sm">
              <div className="flex min-h-11 items-center justify-between gap-3">
                <dt className="text-muted-foreground">Address</dt>
                <dd className="flex items-center">
                  <span className="font-mono">{short(address)}</span>
                  <CopyAddress address={address} />
                </dd>
              </div>
              <div className="flex min-h-11 items-center justify-between gap-3">
                <dt className="text-muted-foreground">Balance</dt>
                <dd className="font-medium">{balance || "Loading…"}</dd>
              </div>
            </dl>
            <div className="mt-2 flex flex-wrap gap-x-5">
              <a
                className="inline-flex min-h-11 items-center text-sm underline underline-offset-4"
                href="https://faucet.solana.com/"
                target="_blank"
                rel="noreferrer"
              >
                Get test funds
              </a>
              <a
                className="inline-flex min-h-11 items-center text-sm underline underline-offset-4"
                href={
                  "https://explorer.solana.com/address/" +
                  address +
                  "?cluster=devnet"
                }
                target="_blank"
                rel="noreferrer"
              >
                View in Explorer
              </a>
            </div>
            <Button
              variant="outline"
              className="mt-3 h-11 w-full"
              onClick={() => {
                setVerified("")
                setFunds({ key: "", text: "" })
                void disconnect()
              }}
            >
              Disconnect
            </Button>
          </div>
        </dialog>
      )}
    </Context.Provider>
  )
}
export function Connect() {
  const { address, open } = useWallet()
  const { connecting, connected } = useUnifiedWallet()
  return (
    <Button
      type="button"
      className="connect h-11 px-4"
      disabled={connecting || (connected && !address)}
      onClick={open}
    >
      <Icon />
      {address ? (
        short(address)
      ) : connecting ? (
        <Spinner />
      ) : connected ? (
        <Spinner />
      ) : (
        "Connect wallet"
      )}
    </Button>
  )
}

// Sits outside disabled forms, so Cancel always works.
export function WalletWait() {
  const { waiting } = useWallet()
  return waiting ? <WalletHelp /> : null
}
function WalletHelp() {
  const { cancel } = useWallet()
  const [late, setLate] = useState(false)
  useEffect(() => {
    const id = setTimeout(() => setLate(true), 6000)
    return () => clearTimeout(id)
  }, [])
  if (!late) return null
  return (
    <div role="status" className="space-y-3 text-sm">
      <p>
        Waiting for your wallet. If no window opened, click your wallet’s icon
        in the browser toolbar.
      </p>
      <Button
        type="button"
        variant="outline"
        className="h-11 w-full"
        onClick={cancel}
      >
        Cancel
      </Button>
    </div>
  )
}
