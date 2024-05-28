
export default function APIReference({ url }) {
  const configuration = {
    theme: 'default',
    spec: {
        url,
    },
    customCss: '.dark-mode { --scalar-background-1: #111; }'
  }

  return <div
    dangerouslySetInnerHTML={{__html: `
      <script id="api-reference" data-configuration='${JSON.stringify(configuration)}'></script>
      <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
    `}}
  />
}
