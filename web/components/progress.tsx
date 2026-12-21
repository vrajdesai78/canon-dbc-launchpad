export function Spinner() {
  return <span role="status" aria-label="Working" className="canon-spinner" />
}
export function Rows() {
  return (
    <div aria-label="Fetching records" role="status">
      {[0, 1, 2, 3].map((i) => (
        <div
          key={i}
          className="flex items-center gap-4 border-b py-5"
          aria-hidden
        >
          <span className="placeholder size-10" />
          <span className="placeholder h-4 w-1/4" />
          <span className="placeholder ml-auto h-4 w-1/5" />
          <span className="placeholder h-4 w-1/6" />
        </div>
      ))}
    </div>
  )
}

export function TradeSkeleton() {
  return (
    <div role="status" aria-label="Fetching trades" aria-busy="true">
      <div aria-hidden className="tape-tools">
        <div className="placeholder h-10 w-3/5 max-w-56" />
        <div className="placeholder h-10 w-24" />
      </div>
      <div aria-hidden className="activity-scroll trade-skeleton">
        <table>
          <thead>
            <tr>
              {[
                "Time (UTC)",
                "Side",
                "Price",
                "Amount",
                "Total",
                "Venue",
                "Fee payer",
                "Tx",
              ].map((label) => (
                <th key={label}>{label}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {[0, 1, 2, 3, 4].map((row) => (
              <tr key={row}>
                {[104, 44, 76, 60, 64, 52, 88, 16].map((width, col) => (
                  <td key={col}>
                    <span
                      className="placeholder"
                      style={{
                        width:
                          col >= 2 && col <= 4
                            ? width - ((col + row) % 3) * 10
                            : width,
                      }}
                    />
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
