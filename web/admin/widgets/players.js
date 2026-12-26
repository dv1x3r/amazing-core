import { w2form, w2grid, w2layout, w2popup, w2utils } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

let selectedPlayerID = null

export function createPlayerLayout() {
  selectedPlayerID = null
  const playerListGrid = new w2grid({
    name: 'playerListGrid',
    header: '<i class="fa fa-users"></i> Players',
    url: {
      get: '/api/v1/player/grid',
    },
    recid: 'id',
    recordHeight: 28,
    multiSelect: false,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: false,
      toolbarEdit: false,
      toolbarDelete: false,
      toolbarSave: false,
      toolbarSearch: true,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        searchable: 'int',
      },
      {
        field: 'oid',
        text: 'Player OID',
        render: 'text',
        size: '135px',
        searchable: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'username',
        text: 'Username',
        render: 'text',
        size: '135px',
        searchable: 'text',
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    onSelect: async function(event) {
      await event.complete
      const selection = event.owner.getSelection()
      selectedPlayerID = selection.length == 1 ? selection[0] : null
      renderActiveTab()
    },
    onDelete: function(event) { event.preventDefault() },
  })

  const subLayout = new w2layout({
    name: 'playerSubLayout',
    padding: 5,
    panels: [
      {
        type: 'main',
        html: createPlayerDetailsForm(),
        tabs: {
          active: 'details',
          tabs: [
            { id: 'details', text: 'Details' },
            { id: 'avatars', text: 'Avatars' },
            { id: 'outfits', text: 'Outfits' },
            { id: 'items', text: 'Items' },
            { id: 'mazes', text: 'Mazes' },
            { id: 'npcs', text: 'NPCs' },
            { id: 'buildings', text: 'Buildings' },
            { id: 'quests', text: 'Quests' },
          ],
          onClick(event) {
            renderActiveTab(event.target)
          }
        }
      },
    ],
    onDestroy: function() {
      if (subLayout.get('main').html.destroy) {
        subLayout.get('main').html.destroy()
      }
    },
  })

  function renderActiveTab(tabID = subLayout.get('main').tabs.active) {
    if (subLayout.get('main').html.destroy) {
      subLayout.get('main').html.destroy()
    }
    switch (tabID) {
      case 'details':
        subLayout.html('main', createPlayerDetailsForm())
        break
      case 'avatars':
        subLayout.html('main', createPlayerAvatarsGrid())
        break
      case 'outfits':
        subLayout.html('main', createPlayerOutfitsGrid())
        break
      case 'items':
        subLayout.html('main', createPlayerItemsGrid())
        break
      case 'mazes':
        subLayout.html('main', createPlayerMazesGrid())
        break
      case 'npcs':
        subLayout.html('main', createPlayerNPCsGrid())
        break
      case 'buildings':
        subLayout.html('main', createPlayerBuildingsGrid())
        break
      case 'quests':
        subLayout.html('main', createPlayerQuestsGrid())
        break
    }
  }

  return new w2layout({
    name: 'playerLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '350px', resizable: true, html: playerListGrid },
      { type: 'main', size: '100%', html: subLayout },
    ],
    onDestroy: function() {
      playerListGrid.destroy()
      subLayout.destroy()
    },
  })
}

function createPlayerDetailsForm() {
  return new w2form({
    name: 'playerDetailsForm',
    url: '/api/v1/player/form',
    recid: selectedPlayerID,
    focus: -1,
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'style="width:100%;" readonly',
          span: 6,
          column: 0,
          group: 'System',
        },
      },
      {
        field: 'oid',
        type: 'text',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Player OID',
          attr: 'style="width:100%;" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'created_at',
        type: 'datetime',
        html: {
          label: 'Created Date',
          attr: 'style="width:100%;" readonly',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'username',
        type: 'text',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Username',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
          group: 'Details',
        },
      },
      {
        field: 'family_name',
        type: 'text',
        required: true,
        disabled: selectedPlayerID == null,
        html: {
          label: 'Family Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'active_avatar',
        type: 'list',
        options: helpers.remoteListOptions(`/api/v1/player/${selectedPlayerID}/avatar/dropdown`),
        disabled: selectedPlayerID == null,
        html: {
          label: 'Active Avatar',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'max_outfits',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Max Outfits',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'wheel_spins_from',
        type: 'datetime',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Wheel Timer Start',
          attr: 'style="width:100%;" placeholder="All spins"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'xp',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'XP',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
          group: 'Progress',
        },
      },
      {
        field: 'coins',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Coins',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'epoints',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'ePoints',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'is_tutorial_completed',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Tutorial Completed',
          span: 6,
          column: 1,
          group: 'Flags',
        },
      },
      {
        field: 'is_chat_allowed',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Chat Allowed',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'is_qa',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Is QA',
          span: 6,
          column: 1,
        },
      },
    ],
    toolbar: {
      items: [
        {
          id: 'save',
          type: 'button',
          text: 'Save',
          icon: 'fa fa-floppy-disk',
          disabled: selectedPlayerID == null,
          onClick: async event => {
            await event.owner.owner.save()
            w2utils.notify('Your changes have been saved.', { timeout: 5000 })
          },
        },
      ],
    },
    onLoad: function(event) { helpers.formatFormDates(event) },
    onSubmit: function(event) { helpers.parseFormDates(event) },
  })
}

function createPlayerAvatarsGrid() {
  return new w2grid({
    name: 'playerAvatarGrid',
    url: {
      get: '/api/v1/player/:id/avatar/grid',
      remove: '/api/v1/player/avatar/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'oid',
        text: 'Player Avatar OID',
        size: '135px',
        render: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'name',
        text: 'Player Avatar Name',
        render: 'text',
        size: '200px',
      },
      {
        field: 'avatar',
        text: 'Avatar',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'outfit_no',
        text: 'Outfit No',
        size: '120px',
        render: 'int',
      },
      {
        field: 'is_active',
        text: 'Active',
        render: 'toggle',
        size: '60px',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerAvatarPopup(event) },
    onEdit: function(event) { openPlayerAvatarPopup(event) },
    onDblClick: function(event) { openPlayerAvatarPopup(event) },
  })
}

function openPlayerAvatarPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerAvatarForm',
    url: '/api/v1/player/:id/avatar/form',
    routeData: { id: selectedPlayerID ?? 0 },
    record: record ?? { outfit_no: 1 },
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
        field: 'oid',
        type: 'text',
        html: {
          label: 'Player Avatar OID',
          attr: 'size="20" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'name',
        type: 'text',
        required: true,
        html: {
          label: 'Player Avatar Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'avatar',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/avatar/dropdown'),
        html: {
          label: 'Avatar',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'outfit_no',
        type: 'int',
        required: true,
        html: {
          label: 'Outfit No',
          attr: 'size="15"',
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
    title: isEditMode ? 'Edit Player Avatar' : 'New Player Avatar',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 340, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function createPlayerOutfitsGrid() {
  return new w2grid({
    name: 'playerOutfitGrid',
    url: {
      get: '/api/v1/player/:id/outfit/grid',
      remove: '/api/v1/player/outfit/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'oid',
        text: 'Player Outfit OID',
        size: '135px',
        render: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'player_avatar',
        text: 'Player Avatar',
        size: '300px',
        render: 'dropdown',
      },
      {
        field: 'outfit_no',
        text: 'Outfit No',
        size: '120px',
        render: 'int',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerOutfitPopup(event) },
    onEdit: function(event) { openPlayerOutfitPopup(event) },
    onDblClick: function(event) { openPlayerOutfitPopup(event) },
  })
}

function openPlayerOutfitPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerOutfitForm',
    url: '/api/v1/player/outfit/form',
    focus: -1,
    record: record ?? { outfit_no: 1 },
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
        field: 'oid',
        type: 'text',
        html: {
          label: 'Player Outfit OID',
          attr: 'size="20" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'player_avatar',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions(`/api/v1/player/${selectedPlayerID}/avatar/dropdown`),
        html: {
          label: 'Player Avatar',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'outfit_no',
        type: 'int',
        required: true,
        html: {
          label: 'Outfit No',
          attr: 'size="15"',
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
    title: isEditMode ? 'Edit Player Outfit' : 'New Player Outfit',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function createPlayerItemsGrid() {
  return new w2grid({
    name: 'playerItemGrid',
    url: {
      get: '/api/v1/player/:id/item/grid',
      remove: '/api/v1/player/item/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'oid',
        text: 'Player Item OID',
        size: '135px',
        render: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'item',
        text: 'Item',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'player_outfit',
        text: 'Player Outfit',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'avatar_slot',
        text: 'Avatar Slot',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'quantity',
        text: 'Quantity',
        size: '120px',
        render: 'int',
      },
      {
        field: 'maze',
        text: 'Placed In',
        size: '300px',
        render: 'text',
      },
      {
        field: 'position',
        text: 'Position',
        size: '150px',
        render: 'text',
      },
      {
        field: 'rotation',
        text: 'Rotation',
        size: '150px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'parent',
        text: 'Attached To',
        size: '300px',
        render: 'text',
      },
      {
        field: 'ordinal',
        text: 'Mount',
        size: '70px',
        render: 'int',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerItemPopup(event) },
    onEdit: function(event) { openPlayerItemPopup(event) },
    onDblClick: function(event) { openPlayerItemPopup(event) },
  })
}

function openPlayerItemPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerItemForm',
    url: '/api/v1/player/:id/item/form',
    routeData: { id: selectedPlayerID ?? 0 },
    focus: -1,
    record: record ?? { quantity: 1 },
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
        field: 'oid',
        type: 'text',
        html: {
          label: 'Player Item OID',
          attr: 'size="20" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'item',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/item/dropdown'),
        html: {
          label: 'Item',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'player_outfit',
        type: 'list',
        options: helpers.remoteListOptions(`/api/v1/player/${selectedPlayerID}/outfit/dropdown`),
        html: {
          label: 'Player Outfit',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'avatar_slot',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/avatar/slot/dropdown'),
        html: {
          label: 'Avatar Slot',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'quantity',
        type: 'int',
        required: true,
        html: {
          label: 'Quantity',
          attr: 'size="15"',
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
    title: isEditMode ? 'Edit Player Item' : 'New Player Item',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 380, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function createPlayerMazesGrid() {
  return new w2grid({
    name: 'playerMazeGrid',
    url: {
      get: '/api/v1/player/:id/maze/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'oid',
        text: 'Player Maze OID',
        size: '135px',
        render: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'house',
        text: 'House',
        size: '300px',
        render: 'text',
      },
      {
        field: 'interior',
        text: 'Interior Container',
        size: '300px',
        render: 'text',
      },
      {
        field: 'items',
        text: 'Placed Items',
        size: '100px',
        render: 'int',
      },
    ],
  })
}

function createPlayerNPCsGrid() {
  return new w2grid({
    name: 'playerNPCGrid',
    url: {
      get: '/api/v1/player/:id/npc/grid',
      remove: '/api/v1/player/npc/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'npc',
        text: 'NPC',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'points',
        text: 'Relationship Points',
        size: '140px',
        render: 'int',
      },
      {
        field: 'is_friend',
        text: 'Friend',
        size: '70px',
        render: 'toggle',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerNPCPopup(event) },
    onEdit: function(event) { openPlayerNPCPopup(event) },
    onDblClick: function(event) { openPlayerNPCPopup(event) },
  })
}

function openPlayerNPCPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerNPCForm',
    url: '/api/v1/player/:id/npc/form',
    routeData: { id: selectedPlayerID ?? 0 },
    focus: -1,
    record: record ?? { points: 0 },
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
        field: 'npc',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/npc/dropdown'),
        html: {
          label: 'NPC',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'points',
        type: 'int',
        required: true,
        html: {
          label: 'Relationship Points',
          attr: 'size="15"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'is_friend',
        type: 'checkbox',
        html: {
          label: 'Is Friend',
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
    title: isEditMode ? 'Edit Player NPC' : 'New Player NPC',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function createPlayerBuildingsGrid() {
  return new w2grid({
    name: 'playerBuildingGrid',
    url: {
      get: '/api/v1/player/:id/building/grid',
      remove: '/api/v1/player/building/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'building',
        text: 'Building',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'stage',
        text: 'Stage',
        size: '70px',
        render: 'int',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerBuildingPopup(event) },
    onEdit: function(event) { openPlayerBuildingPopup(event) },
    onDblClick: function(event) { openPlayerBuildingPopup(event) },
  })
}

function openPlayerBuildingPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerBuildingForm',
    url: '/api/v1/player/:id/building/form',
    routeData: { id: selectedPlayerID ?? 0 },
    focus: -1,
    record: record ?? { stage: 0 },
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
        field: 'building',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/building/dropdown'),
        html: {
          label: 'Building',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'stage',
        type: 'int',
        required: true,
        options: { min: 0 },
        html: {
          label: 'Stage',
          attr: 'size="15"',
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
    title: isEditMode ? 'Edit Player Building' : 'New Player Building',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 260, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function createPlayerQuestsGrid() {
  return new w2grid({
    name: 'playerQuestGrid',
    url: {
      get: '/api/v1/player/:id/quest/grid',
      remove: '/api/v1/player/quest/remove',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
      },
      {
        field: 'oid',
        text: 'Player Quest OID',
        size: '135px',
        render: 'text',
      },
      {
        field: 'oid_str',
        text: 'OID Details',
        size: '135px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'quest',
        text: 'Quest',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'state',
        text: 'State',
        size: '200px',
        render: 'dropdown',
      },
      {
        field: 'created_at',
        text: 'Created at',
        size: '135px',
        render: 'datetime',
      },
      {
        field: 'completed_at',
        text: 'Completed at',
        size: '135px',
        render: 'datetime',
      },
    ],
    onRender: function(event) {
      if (selectedPlayerID == null) {
        event.owner.toolbar.disable('w2ui-add')
      }
    },
    onAdd: function(event) { openPlayerQuestPopup(event) },
    onEdit: function(event) { openPlayerQuestPopup(event) },
    onDblClick: function(event) { openPlayerQuestPopup(event) },
  })
}

function openPlayerQuestPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'playerQuestForm',
    url: '/api/v1/player/:id/quest/form',
    routeData: { id: selectedPlayerID ?? 0 },
    focus: -1,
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
        field: 'oid',
        type: 'text',
        html: {
          label: 'Player Quest OID',
          attr: 'size="20" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'quest',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/quest/dropdown'),
        html: {
          label: 'Quest',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'state',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/quest/state/dropdown'),
        html: {
          label: 'State',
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
    title: isEditMode ? 'Edit Player Quest' : 'New Player Quest',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

