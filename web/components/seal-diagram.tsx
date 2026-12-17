const steps = [
  {
    title: "Your side",
    body: "Yes or no is chosen in the browser. It is not sent in the clear.",
  },
  {
    title: "The seal",
    body: "The browser encrypts that side to this market machine’s public key.",
  },
  {
    title: "The contract",
    body: "The stake is stored where anyone can read it. The ciphertext is stored beside it.",
    split: true,
  },
  {
    title: "The machine",
    body: "Only the key inside Google Confidential Space can open the side.",
  },
  {
    title: "The thaw",
    body: "On Christmas morning the machine signs the snow depth and every side. The contract pays the winning side from the other side’s stake.",
  },
];

export function SealDiagram() {
  return (
    <figure className="seal">
      <figcaption className="aside">How a side stays sealed until the thaw</figcaption>
      <ol>
        {steps.map((step, index) => (
          <li key={step.title}>
            <span className="rail" aria-hidden="true">
              <span className="dot" />
              {index < steps.length - 1 ? <span className="line" /> : null}
            </span>
            <div className="card">
              <h2>{step.title}</h2>
              <p>{step.body}</p>
              {step.split ? (
                <div className="split">
                  <p>
                    <strong>Stake</strong>
                    Public
                  </p>
                  <p>
                    <strong>Side</strong>
                    Sealed
                  </p>
                </div>
              ) : null}
            </div>
          </li>
        ))}
      </ol>
    </figure>
  );
}
