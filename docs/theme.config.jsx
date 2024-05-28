export default {
  logo: <>
  <img src="https://design.oolio.dev/logo/oolio-brandmark-positive.webp" alt="Oolio" width={50}/>
    <span style={{ marginLeft: '.4em', fontWeight: 800 }}>
      Developer
    </span>
  </>,
  project: {
    link: 'https://github.com/oolio-group/loyalty'
  },
  docsRepositoryBase: 'https://github.com/oolio-group/loyalty/tree/main/docs',
  // ... other theme options
  useNextSeoProps() {
    return {
      titleTemplate: '%s - Oolio Developer'
    }
  },
  banner: {
    key: 'wip',
    text: (
      <span>
        🚧 This documentation website is under construction!
      </span>
    )
  }
}
