import { w2form, w2grid, w2layout, w2popup, w2utils } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import * as dashboard from '../dashboard.js'

export function createContainerLayout() {
  const { containerAssetGrid, loadContainerAssets } = createContainerAssetGrid()
  const { containerPackageGrid, loadContainerPackages } = createContainerPackageGrid()
  const containerGrid = createContainerGrid(loadContainer)

  function loadContainer(containerID, name) {
    loadContainerAssets(containerID, name)
    loadContainerPackages(containerID, name)
  }

  const subLayout = new w2layout({
    name: 'containerSubLayout',
    padding: 5,
    panels: [
      { type: 'top', size: '50%', resizable: true, html: containerAssetGrid },
      { type: 'main', size: '50%', html: containerPackageGrid },
    ],
    onDestroy: function() {
      containerAssetGrid.destroy()
      containerPackageGrid.destroy()
    },
  })

  return new w2layout({
    name: 'assetContainerLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: containerGrid },
      { type: 'main', size: '50%', html: subLayout },
    ],
    onRender: function() { loadContainer(0) },
    onDestroy: function() {
      containerGrid.destroy()
      subLayout.destroy()
    },
  })
}

function createContainerGrid(loadContainer) {
  return new w2grid({
    name: 'containerGrid',
    header: '<i class="fa fa-folder-open"></i> Asset Containers',
    url: {
      get: '/api/v1/container/grid',
      remove: '/api/v1/container/remove',
    },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: true,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'oid',
        text: 'Container OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'oid_type',
        text: 'OID Type',
        size: '80px',
        render: 'dropdown',
        sortable: true,
        searchable: { type: 'enum', options: helpers.remoteListOptions('/api/v1/oidtype/dropdown') },
      },
      {
        field: 'name',
        text: 'Container Name',
        size: '200px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'assets',
        text: 'Assets',
        size: '60px',
        sortable: true,
      },
      {
        field: 'packages',
        text: 'Pkgs',
        size: '60px',
        sortable: true,
      },
      {
        field: 'ptag',
        text: 'PTag',
        size: '90px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'oid', direction: 'desc' },
    ],
    onAdd: function(event) { openContainerPopup(event) },
    onEdit: function(event) { openContainerPopup(event) },
    onDblClick: function(event) { openContainerPopup(event) },
    onSearch: function(event) { helpers.searchAllFilter(event) },
    onSelect: async function(event) {
      await event.complete
      const selection = event.owner.getSelection()
      const container = selection.length == 1 ? event.owner.get(selection[0]) : null
      loadContainer(container?.id ?? 0, container?.name)
    },
    onDelete: async function(event) {
      await event.complete
      loadContainer(0)
    },
  })
}

export function createContainerAssetGrid() {
  const header = '<i class="fa fa-list"></i> Asset Map'
  const containerAssetGrid = new w2grid({
    name: `containerAssetGrid_${Date.now()}`,
    header: header,
    url: {
      get: '/api/v1/container/:id/asset/grid',
      save: '/api/v1/container/asset/grid',
      remove: '/api/v1/container/asset/remove',
    },
    routeData: { id: 0 },
    recid: 'id',
    recordHeight: 24,
    reorderRows: true,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: false,
      toolbarDelete: true,
      toolbarSave: true,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'win_asset',
        text: 'Windows Asset',
        render: 'dropdown-tooltip',
        size: '50%',
        min: 120,
        style: 'font-size: 10px;',
        editable: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        tooltip: 'Main file of the row, its asset type and group are used for all clients; can be empty only when the Unity 3 asset is set',
      },
      {
        field: 'osx_asset',
        text: 'OSX Asset',
        render: 'dropdown-tooltip',
        size: '50%',
        min: 120,
        style: 'font-size: 10px;',
        editable: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        tooltip: 'Overrides the Windows asset on macOS; empty means the Windows asset is used there too',
      },
      {
        field: 'unity3_asset',
        text: 'Unity 3 Asset',
        render: 'dropdown-tooltip',
        size: '50%',
        min: 120,
        style: 'font-size: 10px;',
        editable: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        tooltip: 'Bundle for the old client on Unity 3; not needed for texts, images and audio',
      },
      {
        field: 'res_name',
        text: 'Res Name',
        size: '120px',
        render: 'text-tooltip',
        style: 'font-size: 10px;',
        editable: { type: 'text' },
        tooltip: 'Overrides the name of the asset for all clients; empty means its own name',
      },
    ],
    contextMenu: [
      { id: 'win_asset', text: 'Go to Windows Asset', icon: 'fa-brands fa-windows' },
      { id: 'osx_asset', text: 'Go to OSX Asset', icon: 'fa-brands fa-apple' },
      { id: 'unity3_asset', text: 'Go to Unity 3 Asset', icon: 'fa-brands fa-unity' },
    ],
    onContextMenu: function(event) {
      const record = event.owner.get(event.detail.recid)
      event.owner.contextMenu.forEach(item => {
        item.disabled = !record?.[item.id]?.id
      })
    },
    onContextMenuClick: async function(event) {
      const asset = event.owner.get(event.detail.recid)[event.detail.menuItem.id]
      await dashboard.dashboardSidebar.get('assets').onClick()
      const assetGrid = dashboard.tabManager.GetTabs().get('assets').component
      assetGrid.search([{ field: 'id', value: asset.id }])
    },
    onAdd: function(event) { openContainerAssetPopup(event) },
    onSave: function(event) { helpers.reloadOnSuccess(event) },
    onReorderRow: function(event) { helpers.w2reorder(event, { url: '/api/v1/container/asset/reorder' }) },
  })

  async function loadContainerAssets(containerID, name) {
    containerAssetGrid.routeData.id = containerID
    containerAssetGrid.header = name ? `${header}: ${w2utils.encodeTags(name)}` : header
    if (containerID == 0) {
      containerAssetGrid.clear()
      containerAssetGrid.toolbar.disable('w2ui-add')
    } else {
      await containerAssetGrid.reload()
      containerAssetGrid.toolbar.enable('w2ui-add')
    }
  }

  return { containerAssetGrid, loadContainerAssets }
}

export function createContainerPackageGrid() {
  const header = '<i class="fa fa-box-open"></i> Asset Packages'
  const containerPackageGrid = new w2grid({
    name: `containerPackageGrid_${Date.now()}`,
    header: header,
    url: {
      get: '/api/v1/container/:id/package/grid',
      save: '/api/v1/container/package/grid',
      remove: '/api/v1/container/package/remove',
    },
    routeData: { id: 0 },
    recid: 'id',
    recordHeight: 24,
    reorderRows: true,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: false,
      toolbarDelete: true,
      toolbarSave: true,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'package',
        text: 'Package',
        render: 'dropdown-tooltip',
        size: '100%',
        style: 'font-size: 10px;',
        editable: helpers.remoteListOptions('/api/v1/container/package/dropdown'),
      },
    ],
    onAdd: function(event) { openContainerPackagePopup(event) },
    onSave: function(event) { helpers.reloadOnSuccess(event) },
    onReorderRow: function(event) { helpers.w2reorder(event, { url: '/api/v1/container/package/reorder' }) },
  })

  async function loadContainerPackages(containerID, name) {
    containerPackageGrid.routeData.id = containerID
    containerPackageGrid.header = name ? `${header}: ${w2utils.encodeTags(name)}` : header
    if (containerID == 0) {
      containerPackageGrid.clear()
      containerPackageGrid.toolbar.disable('w2ui-add')
    } else {
      await containerPackageGrid.reload()
      containerPackageGrid.toolbar.enable('w2ui-add')
    }
  }

  return { containerPackageGrid, loadContainerPackages }
}

function openContainerPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'containerForm',
    url: '/api/v1/container/form',
    record: record,
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'size="15" readonly',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'oid_type',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/oidtype/dropdown'),
        html: {
          label: 'Container OID',
          attr: 'size="15" placeholder="OID Type"',
          text: ' @oid',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'oid',
        type: 'text',
        html: {
          label: '',
          attr: 'size="20" placeholder="Automatic"',
          anchor: '@oid',
        },
      },
      {
        field: 'name',
        type: 'text',
        required: true,
        html: {
          label: 'Container Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'ptag',
        type: 'text',
        html: {
          label: 'PTag',
          attr: 'style="width:100%;" placeholder="only for a package: coremaze (yard), maze.house (house)"',
          span: 6,
          column: 0,
        },
      },
    ],
    actions: {
      async Save() {
        const res = await this.save()
        if (res.status == 'success') {
          event.owner.reload()
          w2popup.close()
        }
      },
      Cancel() { w2popup.close() },
    },
  })
  w2popup.open({
    title: isEditMode ? 'Edit Container' : 'New Container',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function openContainerAssetPopup(event) {
  const form = new w2form({
    name: 'containerAssetForm',
    url: '/api/v1/container/:id/asset/form',
    routeData: { id: event.owner.routeData.id },
    focus: -1,
    fields: [
      {
        field: 'win_asset',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        html: {
          label: 'Windows Asset',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'osx_asset',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        html: {
          label: 'OSX Asset',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'unity3_asset',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/asset/dropdown'),
        html: {
          label: 'Unity 3 Asset',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'res_name',
        type: 'text',
        html: {
          label: 'Res Name',
          attr: 'style="width:100%;" placeholder="Name of the asset"',
          span: 6,
          column: 0,
        },
      },
    ],
    actions: {
      async Save() {
        const res = await this.save()
        if (res.status == 'success') {
          event.owner.reload()
          w2popup.close()
        }
      },
      Cancel() { w2popup.close() },
    },
  })
  w2popup.open({
    title: 'Add Asset',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function openContainerPackagePopup(event) {
  const form = new w2form({
    name: 'containerPackageForm',
    url: '/api/v1/container/:id/package/form',
    routeData: { id: event.owner.routeData.id },
    focus: -1,
    fields: [
      {
        field: 'package',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/container/package/dropdown'),
        html: {
          label: 'Package',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
    ],
    actions: {
      async Save() {
        const res = await this.save()
        if (res.status == 'success') {
          event.owner.reload()
          w2popup.close()
        }
      },
      Cancel() { w2popup.close() },
    },
  })
  w2popup.open({
    title: 'Add Package',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 180, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

