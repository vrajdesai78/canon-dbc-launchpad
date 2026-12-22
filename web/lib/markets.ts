import parents from "./parents.json"
export const treasury = "DjYdSSekAf3JXmCQTmZrQHZZV1aWCRzQo8LX9uhEN58h"
type BurnReceipt = {
  signature: string
  amount: number
  label: string
  slot?: number
  gross?: number
}
export const burnReceipts: Record<string, BurnReceipt[]> = {}
export const migrations: Record<string, string> = {
  A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje:
    "5GaNvKjyCWj9deQGppc7X9tFaurjVQcUxKN48j4BxTYTAs8kCgvTkfT5TZNKxpfmxEhfHWy56JTepvasmRHEaWzH",
  Anuk5F1ZnaSvQQDieS3M1p5DfY6i1UhHtFdyEJu1JoLv:
    "2gajd1h2hWjLhGEUgATCqDCgq4jrtPE3uRTMrE8Z5uZNpyFVtHgmywARqockg5HdZG8oxFPdd68RBW3NWohpQapz",
  wDfuLEQfgRxgQ1nhHPH6fxVZgtM27UG2Xoj9wyv2o2T:
    "4epwvjRtvjjSNvDhdvu989qLwfmZkXLoZJbWeR6GufrHoZTgNubHR3ugeAnnzQQBGsKFjVbC3ycXS7xUE8rXUVhL",
  "3ra1Bph8S7N4y6mwk6UnfEKuJs6jm5WHZjgjnD7tepdw":
    "3ZvB2Gzk9Sw8wUpTLApmhWT6ChHZMnbvwMbndghbQUqR2GZej1vr4fwVyjenCeW9E9cWqbrHxPeJB7dhzNpgmMMz",
}
// Must match api/internal/launch/parents.json. A Go test compares the two.
export const parentMints: Record<string, string> = Object.fromEntries(
  parents.map((p) => [p.symbol, p.mint])
)
// Every launch against a parent reuses its one verified config.
export const sharedConfigs: Record<string, string> = Object.fromEntries(
  parents.map((p) => [p.mint, p.config])
)
export const pairArt: Record<string, string> = {
  ...Object.fromEntries(parents.map((p) => [p.mint, p.image])),
  "2KM1Fz1XiZgVUdSmR92XJ6nYSQepNb5HV29VFZm5bUm5": "/ecosystems/BMAS.jpg",
  "8pDWesk72Mz7WSB5FyhkU7QkTCPZhL6HeqYpiDqyKnVm": "/ecosystems/DRIP.svg",
  "8hfos6GNGKDcRnpKJ4ezNGHizf2RSTXougynLgxdGqop": "/ecosystems/GUILD.svg",
  "8sHp9R24NHXHpyqFxVqqVDGYXXBWTCE4xeAx4rxTeTff": "/ecosystems/ARMY.svg",
  FsfxssYednS6aN8z65RxzPiTGKfJ4LD6ePWQzkVDQmSp: "/ecosystems/JPD.svg",
  "2GSYVeeaPThY5hdY5gQWnYrVGULiHjFg8Q3xC6w3y2T8": "/ecosystems/GUARD.svg",
  "8EsCKyhiSo9Bs6kvjfqKfq5y7EMdSdZ4tQZ2gxRBSvjE": "/ecosystems/YLAB.svg",
  FPLVGC6kqAU5wRkRdkp84GZNf3eJjyyYtskTfR2s8ZXa: "/ecosystems/BREW.svg",
  ETwjq8uM3YHSHown4pwTp2mBfBdQbSvBYT9LpigoT251: "/ecosystems/ARCADE.svg",
}
