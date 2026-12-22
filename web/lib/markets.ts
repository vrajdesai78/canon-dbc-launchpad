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
export const parentMints: Record<string, string> = {
  MET: "A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje",
  JUP: "Anuk5F1ZnaSvQQDieS3M1p5DfY6i1UhHtFdyEJu1JoLv",
  KMNO: "wDfuLEQfgRxgQ1nhHPH6fxVZgtM27UG2Xoj9wyv2o2T",
  BONK: "3ra1Bph8S7N4y6mwk6UnfEKuJs6jm5WHZjgjnD7tepdw",
}
export const pairArt: Record<string, string> = {
  A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje: "/ecosystems/MET.png",
  Anuk5F1ZnaSvQQDieS3M1p5DfY6i1UhHtFdyEJu1JoLv: "/ecosystems/JUP.png",
  wDfuLEQfgRxgQ1nhHPH6fxVZgtM27UG2Xoj9wyv2o2T: "/ecosystems/KMNO.png",
  "3ra1Bph8S7N4y6mwk6UnfEKuJs6jm5WHZjgjnD7tepdw": "/ecosystems/BONK.jpg",
  "8pDWesk72Mz7WSB5FyhkU7QkTCPZhL6HeqYpiDqyKnVm": "/ecosystems/DRIP.svg",
  "8hfos6GNGKDcRnpKJ4ezNGHizf2RSTXougynLgxdGqop": "/ecosystems/GUILD.svg",
  "8sHp9R24NHXHpyqFxVqqVDGYXXBWTCE4xeAx4rxTeTff": "/ecosystems/ARMY.svg",
  FsfxssYednS6aN8z65RxzPiTGKfJ4LD6ePWQzkVDQmSp: "/ecosystems/JPD.svg",
  "2GSYVeeaPThY5hdY5gQWnYrVGULiHjFg8Q3xC6w3y2T8": "/ecosystems/GUARD.svg",
  "8EsCKyhiSo9Bs6kvjfqKfq5y7EMdSdZ4tQZ2gxRBSvjE": "/ecosystems/YLAB.svg",
  FPLVGC6kqAU5wRkRdkp84GZNf3eJjyyYtskTfR2s8ZXa: "/ecosystems/BREW.svg",
  ETwjq8uM3YHSHown4pwTp2mBfBdQbSvBYT9LpigoT251: "/ecosystems/ARCADE.svg",
}
