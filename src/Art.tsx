import { motion } from "framer-motion";
export function Art() {
  return (
    <svg className="art" viewBox="0 0 600 340" aria-hidden>
      <defs>
        {[
          ["#a89fff", "#6454ed", "#342581"],
          ["#493bb0", "#21195a", "#14103a"],
          ["#201951", "#383091", "#7561fe"],
          ["#fff", "#bdacff", "#7656ff"],
        ].map((colors, i) => (
          <linearGradient id={"g" + i} key={i} x2="1" y2=".25">
            {colors.map((c, j) => (
              <stop key={c} offset={j / 2} stopColor={c} />
            ))}
          </linearGradient>
        ))}
        <pattern id="mesh" width="96" height="44" patternUnits="userSpaceOnUse">
          <path
            stroke="#968cff"
            opacity=".23"
            fill="none"
            d="M0 0L96 44M0 44L96 0"
          />
        </pattern>
        <filter id="blur" x="-100%" y="-150%" width="300%" height="400%">
          <feGaussianBlur stdDeviation="5" />
        </filter>
        <g id="cube" stroke="#bab4ff" strokeWidth=".8">
          <path fill="url(#g0)" d="M0 0l25 -12 25 12 -25 12Z" />
          <path fill="url(#g1)" d="M0 0v28l25 13V12Z" />
          <path fill="url(#g2)" d="M25 12v29l25 -13V0Z" />
        </g>
      </defs>
      <path fill="url(#mesh)" d="M0 0H600V340H0Z" />
      {[0, 1, 2, 3].map((i) => (
        <g
          key={i}
          transform={
            "translate(300 214) scale(" +
            (i % 2 ? 1 : -1) +
            " " +
            (i > 1 ? 1 : -1) +
            ")"
          }
        >
          <path d="M0 0L168 77l55 -25 88 40" fill="none" stroke="#8f84ff" />
          <circle cx="168" cy="77" r="4" fill="white" />
          <circle cx="168" cy="77" r="9" fill="#826aff" filter="url(#blur)" />
        </g>
      ))}
      {[
        [75, 166, 0.85],
        [456, 95, 0.74],
        [474, 243, 0.49],
        [156, 57, 0.41],
      ].map(([x, y, s], i) => (
        <motion.g
          key={i}
          animate={{ y: [y, y - 8, y] }}
          transition={{ duration: 4 + i, repeat: Infinity }}
        >
          <use
            href="#cube"
            transform={"translate(" + x + " 0) scale(" + s + ")"}
          />
        </motion.g>
      ))}
      {[2, 1, 0].map((i) => (
        <g key={i} transform={"translate(300 " + (105 + i * 51) + ")"}>
          <path
            d="M-127 32L0 93 127 32"
            fill="none"
            stroke="#8e53ff"
            strokeWidth="14"
            filter="url(#blur)"
          />
          <path
            fill="url(#g1)"
            stroke="#afa3ff"
            d="M-130 0V30Q-130 36 -122 40L-8 94Q0 98 8 94L122 40Q130 36 130 30V0Z"
          />
          <path fill="url(#g2)" d="M0 63V95L121 39Q129 36 129 30V0Z" />
          <path
            fill="none"
            stroke="url(#g3)"
            strokeWidth="3"
            d="M-129 30Q-129 36 -120 40L-8 93Q0 97 8 93L120 40Q129 36 129 30"
          />
          <path
            fill={i ? "#5540dd" : "url(#g0)"}
            stroke="#c5baff"
            strokeWidth="2"
            d="M-124 -7L-10 -60Q0 -65 10 -60L124 -7Q137 0 124 7L10 60Q0 65 -10 60L-124 7Q-137 0 -124 -7Z"
          />
          {[0, 1, 2].map((j) => (
            <circle
              key={j}
              cx={-109 + j * 10}
              cy={28 + j * 4.7}
              r="2.65"
              fill={j ? "#e7e5ff" : "#67ffec"}
            />
          ))}
          {Array.from({ length: 12 }, (_, j) => (
            <rect
              key={j}
              transform={
                "translate(" +
                (46 + j * 6) +
                " " +
                (48 - j * 2.8) +
                ") skewY(-25)"
              }
              width="3"
              height="13"
              fill="#191447"
            />
          ))}
          {!i && (
            <g transform="matrix(1 .46 -1 .46 0 0)">
              <path
                fill="white"
                d="M-36 -31H36V-16L-10 15H36V31H-36V16L10 -15H-36Z"
              />
            </g>
          )}
        </g>
      ))}
    </svg>
  );
}
