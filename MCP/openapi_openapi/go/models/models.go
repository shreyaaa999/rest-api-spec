package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// OpenURLAction represents the OpenURLAction schema from the OpenAPI specification
type OpenURLAction struct {
	Url string `json:"url"`
	TypeField string `json:"type"`
}

// WebhookLibraryPublishPayload represents the WebhookLibraryPublishPayload schema from the OpenAPI specification
type WebhookLibraryPublishPayload struct {
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Deleted_components []LibraryItemData `json:"deleted_components"` // Components that were deleted by the library publish
	Triggered_by User `json:"triggered_by"` // A description of a user.
	File_key string `json:"file_key"` // The key of the file that was published
	Modified_components []LibraryItemData `json:"modified_components"` // Components that were modified by the library publish
	Library_item LibraryItemData `json:"library_item"` // An object representing the library item information in the payload of the `LIBRARY_PUBLISH` event
	Modified_styles []LibraryItemData `json:"modified_styles"` // Styles that were modified by the library publish
	Created_components []LibraryItemData `json:"created_components"` // Components that were created by the library publish
	Deleted_variables []LibraryItemData `json:"deleted_variables"` // Variables that were deleted by the library publish
	Description string `json:"description,omitempty"` // Description of the library publish
	Modified_variables []LibraryItemData `json:"modified_variables"` // Variables that were modified by the library publish
	Event_type string `json:"event_type"`
	File_name string `json:"file_name"` // The name of the file that was published
	Created_styles []LibraryItemData `json:"created_styles"` // Styles that were created by the library publish
	Created_variables []LibraryItemData `json:"created_variables"` // Variables that were created by the library publish
	Deleted_styles []LibraryItemData `json:"deleted_styles"` // Styles that were deleted by the library publish
}

// LibraryAnalyticsComponentUsagesByFile represents the LibraryAnalyticsComponentUsagesByFile schema from the OpenAPI specification
type LibraryAnalyticsComponentUsagesByFile struct {
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the file belongs to.
	File_name string `json:"file_name"` // The name of the file using the library.
	Team_name string `json:"team_name"` // The name of the team the file belongs to.
	Usages float64 `json:"usages"` // The number of component instances from the library used within the file.
}

// LibraryAnalyticsStyleUsagesByAsset represents the LibraryAnalyticsStyleUsagesByAsset schema from the OpenAPI specification
type LibraryAnalyticsStyleUsagesByAsset struct {
	Style_type string `json:"style_type"` // The type of the style.
	Teams_using float64 `json:"teams_using"` // The number of teams using the style within the organization.
	Usages float64 `json:"usages"` // The number of usages of the style within the organization.
	Files_using float64 `json:"files_using"` // The number of files using the style within the organization.
	Style_key string `json:"style_key"` // Unique, stable id of the style.
	Style_name string `json:"style_name"` // The name of the style.
}

// ArcData represents the ArcData schema from the OpenAPI specification
type ArcData struct {
	Endingangle float64 `json:"endingAngle"` // End of the sweep in radians.
	Innerradius float64 `json:"innerRadius"` // Inner radius value between 0 and 1
	Startingangle float64 `json:"startingAngle"` // Start of the sweep in radians.
}

// MultitoneNoiseEffect represents the MultitoneNoiseEffect schema from the OpenAPI specification
type MultitoneNoiseEffect struct {
	Opacity float64 `json:"opacity"` // The opacity of the noise effect
	Noisetype string `json:"noiseType"` // The string literal 'MULTITONE' representing the noise type.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Color RGBA `json:"color"` // An RGBA color
	Density float64 `json:"density"` // The density of the noise effect
	Noisesize float64 `json:"noiseSize"` // The size of the noise effect
	TypeField string `json:"type"` // The string literal 'NOISE' representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether the noise effect is visible.
}

// TableNode represents the TableNode schema from the OpenAPI specification
type TableNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "TABLE"
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
}

// Path represents the Path schema from the OpenAPI specification
type Path struct {
	Windingrule string `json:"windingRule"` // The winding rule for the path (same as in SVGs). This determines whether a given point in space is inside or outside the path.
	Overrideid float64 `json:"overrideID,omitempty"` // If there is a per-region fill, this refers to an ID in the `fillOverrideTable`.
	Path string `json:"path"` // A series of path commands that encodes how to draw the path.
}

// TransitionSourceTrait represents the TransitionSourceTrait schema from the OpenAPI specification
type TransitionSourceTrait struct {
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
}

// StrokeWeights represents the StrokeWeights schema from the OpenAPI specification
type StrokeWeights struct {
	Bottom float64 `json:"bottom"` // The bottom stroke weight.
	Left float64 `json:"left"` // The left stroke weight.
	Right float64 `json:"right"` // The right stroke weight.
	Top float64 `json:"top"` // The top stroke weight.
}

// ActivityLogProjectEntity represents the ActivityLogProjectEntity schema from the OpenAPI specification
type ActivityLogProjectEntity struct {
	Id string `json:"id"` // Unique identifier of the project.
	Name string `json:"name"` // Name of the project.
	TypeField string `json:"type"` // The type of entity.
}

// Trigger represents the Trigger schema from the OpenAPI specification
type Trigger struct {
}

// VariableCollectionUpdate represents the VariableCollectionUpdate schema from the OpenAPI specification
type VariableCollectionUpdate struct {
	Name string `json:"name,omitempty"` // The name of this variable collection.
	Action string `json:"action"` // The action to perform for the variable collection.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing,omitempty"` // Whether this variable collection is hidden when publishing the current file as a library.
	Id string `json:"id"` // The id of the variable collection to update.
}

// DefaultShapeTraits represents the DefaultShapeTraits schema from the OpenAPI specification
type DefaultShapeTraits struct {
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
}

// Easing represents the Easing schema from the OpenAPI specification
type Easing struct {
	Easingfunctionspring map[string]interface{} `json:"easingFunctionSpring,omitempty"` // A spring function that defines the easing.
	TypeField string `json:"type"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Easingfunctioncubicbezier map[string]interface{} `json:"easingFunctionCubicBezier,omitempty"` // A cubic bezier curve that defines the easing.
}

// PaymentStatus represents the PaymentStatus schema from the OpenAPI specification
type PaymentStatus struct {
	TypeField string `json:"type,omitempty"` // The current payment status of the user on the resource, as a string enum: - `UNPAID`: user has not paid for the resource - `PAID`: user has an active purchase on the resource - `TRIAL`: user is in the trial period for a subscription resource
}

// ActivityLogTeamEntity represents the ActivityLogTeamEntity schema from the OpenAPI specification
type ActivityLogTeamEntity struct {
	Id string `json:"id"` // Unique identifier of the team.
	Name string `json:"name"` // Name of the team.
	TypeField string `json:"type"` // The type of entity.
}

// HasLayoutTrait represents the HasLayoutTrait schema from the OpenAPI specification
type HasLayoutTrait struct {
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
}

// ResponsePagination represents the ResponsePagination schema from the OpenAPI specification
type ResponsePagination struct {
	Next_page string `json:"next_page,omitempty"` // A URL that calls the next page of the response.
	Prev_page string `json:"prev_page,omitempty"` // A URL that calls the previous page of the response.
}

// HasBlendModeAndOpacityTrait represents the HasBlendModeAndOpacityTrait schema from the OpenAPI specification
type HasBlendModeAndOpacityTrait struct {
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
}

// ComponentSet represents the ComponentSet schema from the OpenAPI specification
type ComponentSet struct {
	Key string `json:"key"` // The key of the component set
	Name string `json:"name"` // Name of the component set
	Remote bool `json:"remote,omitempty"` // Whether this component set is a remote component set that doesn't live in this file
	Description string `json:"description"` // The description of the component set as entered in the editor
	Documentationlinks []DocumentationLink `json:"documentationLinks,omitempty"` // An array of documentation links attached to this component set
}

// MinimalStrokesTrait represents the MinimalStrokesTrait schema from the OpenAPI specification
type MinimalStrokesTrait struct {
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
}

// DocumentationLink represents the DocumentationLink schema from the OpenAPI specification
type DocumentationLink struct {
	Uri string `json:"uri"` // Should be a valid URI (e.g. https://www.figma.com).
}

// LineNode represents the LineNode schema from the OpenAPI specification
type LineNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "LINE"
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
}

// Comment represents the Comment schema from the OpenAPI specification
type Comment struct {
	Resolved_at string `json:"resolved_at,omitempty"` // If set, the UTC ISO 8601 time the comment was resolved
	Parent_id string `json:"parent_id,omitempty"` // If present, the id of the comment to which this is the reply
	File_key string `json:"file_key"` // The file in which the comment lives
	Id string `json:"id"` // Unique identifier for comment.
	Message string `json:"message"` // The content of the comment
	User User `json:"user"` // A description of a user.
	Client_meta interface{} `json:"client_meta"` // Positioning information of the comment. Includes information on the location of the comment pin, which is either the absolute coordinates on the canvas or a relative offset within a frame. If the comment is a region, it will also contain the region height, width, and position of the anchor in regards to the region.
	Created_at string `json:"created_at"` // The UTC ISO 8601 time at which the comment was left
	Order_id string `json:"order_id"` // Only set for top level comments. The number displayed with the comment in the UI
	Reactions []Reaction `json:"reactions"` // An array of reactions to the comment
}

// LocalVariable represents the LocalVariable schema from the OpenAPI specification
type LocalVariable struct {
	Deletedbutreferenced bool `json:"deletedButReferenced,omitempty"` // Indicates that the variable was deleted in the editor, but the document may still contain references to the variable. References to the variable may exist through bound values or variable aliases.
	Key string `json:"key"` // The key of this variable.
	Resolvedtype string `json:"resolvedType"` // The resolved type of the variable.
	Variablecollectionid string `json:"variableCollectionId"` // The id of the variable collection that contains this variable.
	Description string `json:"description"` // The description of this variable.
	Name string `json:"name"` // The name of this variable.
	Codesyntax VariableCodeSyntax `json:"codeSyntax"` // An object containing platform-specific code syntax definitions for a variable. All platforms are optional.
	Id string `json:"id"` // The unique identifier of this variable.
	Remote bool `json:"remote"` // Whether this variable is remote.
	Scopes []string `json:"scopes"` // An array of scopes in the UI where this variable is shown. Setting this property will show/hide this variable in the variable picker UI for different fields. Setting scopes for a variable does not prevent that variable from being bound in other scopes (for example, via the Plugin API). This only limits the variables that are shown in pickers within the Figma UI.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing"` // Whether this variable is hidden when publishing the current file as a library. If the parent `VariableCollection` is marked as `hiddenFromPublishing`, then this variable will also be hidden from publishing via the UI. `hiddenFromPublishing` is independently toggled for a variable and collection. However, both must be true for a given variable to be publishable.
	Valuesbymode map[string]interface{} `json:"valuesByMode"` // The values for each mode of this variable.
}

// LayoutConstraint represents the LayoutConstraint schema from the OpenAPI specification
type LayoutConstraint struct {
	Horizontal string `json:"horizontal"` // Horizontal constraint (relative to containing frame) as an enum: - `LEFT`: Node is laid out relative to left of the containing frame - `RIGHT`: Node is laid out relative to right of the containing frame - `CENTER`: Node is horizontally centered relative to containing frame - `LEFT_RIGHT`: Both left and right of node are constrained relative to containing frame (node stretches with frame) - `SCALE`: Node scales horizontally with containing frame
	Vertical string `json:"vertical"` // Vertical constraint (relative to containing frame) as an enum: - `TOP`: Node is laid out relative to top of the containing frame - `BOTTOM`: Node is laid out relative to bottom of the containing frame - `CENTER`: Node is vertically centered relative to containing frame - `TOP_BOTTOM`: Both top and bottom of node are constrained relative to containing frame (node stretches with frame) - `SCALE`: Node scales vertically with containing frame
}

// RectangleNode represents the RectangleNode schema from the OpenAPI specification
type RectangleNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "RECTANGLE"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
}

// RGBA represents the RGBA schema from the OpenAPI specification
type RGBA struct {
	G float64 `json:"g"` // Green channel value, between 0 and 1.
	R float64 `json:"r"` // Red channel value, between 0 and 1.
	A float64 `json:"a"` // Alpha channel value, between 0 and 1.
	B float64 `json:"b"` // Blue channel value, between 0 and 1.
}

// CornerTrait represents the CornerTrait schema from the OpenAPI specification
type CornerTrait struct {
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
}

// PublishedComponent represents the PublishedComponent schema from the OpenAPI specification
type PublishedComponent struct {
	Description string `json:"description"` // The description of the component as entered by the publisher.
	File_key string `json:"file_key"` // The unique identifier of the Figma file that contains the component.
	Thumbnail_url string `json:"thumbnail_url,omitempty"` // A URL to a thumbnail image of the component.
	User User `json:"user"` // A description of a user.
	Key string `json:"key"` // The unique identifier for the component.
	Created_at string `json:"created_at"` // The UTC ISO 8601 time when the component was created.
	Name string `json:"name"` // The name of the component.
	Updated_at string `json:"updated_at"` // The UTC ISO 8601 time when the component was last updated.
	Node_id string `json:"node_id"` // The unique identifier of the component node within the Figma file.
	Containing_frame FrameInfo `json:"containing_frame,omitempty"` // Data on the frame a component resides in.
}

// VariableUpdate represents the VariableUpdate schema from the OpenAPI specification
type VariableUpdate struct {
	Codesyntax VariableCodeSyntax `json:"codeSyntax,omitempty"` // An object containing platform-specific code syntax definitions for a variable. All platforms are optional.
	Description string `json:"description,omitempty"` // The description of this variable.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing,omitempty"` // Whether this variable is hidden when publishing the current file as a library.
	Id string `json:"id"` // The id of the variable to update.
	Name string `json:"name,omitempty"` // The name of this variable.
	Scopes []string `json:"scopes,omitempty"` // An array of scopes in the UI where this variable is shown. Setting this property will show/hide this variable in the variable picker UI for different fields.
	Action string `json:"action"` // The action to perform for the variable.
}

// ExportSetting represents the ExportSetting schema from the OpenAPI specification
type ExportSetting struct {
	Constraint Constraint `json:"constraint"` // Sizing constraint for exports.
	Format string `json:"format"`
	Suffix string `json:"suffix"`
}

// TypeStyle represents the TypeStyle schema from the OpenAPI specification
type TypeStyle struct {
	Textdecoration string `json:"textDecoration,omitempty"` // Text decoration applied to the node, default is none.
	Texttruncation string `json:"textTruncation,omitempty"` // Whether this text node will truncate with an ellipsis when the text contents is larger than the text node.
	Isoverrideovertextstyle bool `json:"isOverrideOverTextStyle,omitempty"` // Whether or not this style has overrides over a text style. The possible fields to override are semanticWeight, semanticItalic, hyperlink, and textDecoration. If this is true, then those fields are overrides if present.
	Lineheightpercent float64 `json:"lineHeightPercent,omitempty"` // Line height as a percentage of normal line height. This is deprecated; in a future version of the API only lineHeightPx and lineHeightPercentFontSize will be returned.
	Lineheightpercentfontsize float64 `json:"lineHeightPercentFontSize,omitempty"` // Line height as a percentage of the font size. Only returned when `lineHeightPercent` (deprecated) is not 100.
	Paragraphindent float64 `json:"paragraphIndent,omitempty"` // Paragraph indentation in px, 0 if not present.
	Textautoresize string `json:"textAutoResize,omitempty"` // Dimensions along which text will auto resize, default is that the text does not auto-resize. TRUNCATE means that the text will be shortened and trailing text will be replaced with "…" if the text contents is larger than the bounds. `TRUNCATE` as a return value is deprecated and will be removed in a future version. Read from `textTruncation` instead.
	Lineheightpx float64 `json:"lineHeightPx,omitempty"` // Line height in px.
	Paragraphspacing float64 `json:"paragraphSpacing,omitempty"` // Space between paragraphs in px, 0 if not present.
	Lineheightunit string `json:"lineHeightUnit,omitempty"` // The unit of the line height value specified by the user.
	Listspacing float64 `json:"listSpacing,omitempty"` // Space between list items in px, 0 if not present.
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this style
	Maxlines float64 `json:"maxLines,omitempty"` // When `textTruncation: "ENDING"` is set, `maxLines` determines how many lines a text node can grow to before it truncates.
	Fills []interface{} `json:"fills,omitempty"` // An array of fill paints applied to the characters.
	Fontweight float64 `json:"fontWeight,omitempty"` // Numeric font weight.
	Semanticweight string `json:"semanticWeight,omitempty"` // Indicates how the font weight was overridden when there is a text style override.
	Textalignhorizontal string `json:"textAlignHorizontal,omitempty"` // Horizontal text alignment as string enum.
	Textalignvertical string `json:"textAlignVertical,omitempty"` // Vertical text alignment as string enum.
	Fontstyle string `json:"fontStyle,omitempty"` // Describes visual weight or emphasis, such as Bold or Italic.
	Hyperlink Hyperlink `json:"hyperlink,omitempty"` // A link to either a URL or another frame (node) in the document.
	Italic bool `json:"italic,omitempty"` // Whether or not text is italicized.
	Semanticitalic string `json:"semanticItalic,omitempty"` // Indicates how the font style was overridden when there is a text style override.
	Opentypeflags map[string]interface{} `json:"opentypeFlags,omitempty"` // A map of OpenType feature flags to 1 or 0, 1 if it is enabled and 0 if it is disabled. Note that some flags aren't reflected here. For example, SMCP (small caps) is still represented by the `textCase` field.
	Fontpostscriptname string `json:"fontPostScriptName,omitempty"` // PostScript font name.
	Letterspacing float64 `json:"letterSpacing,omitempty"` // Space between characters in px.
	Textcase string `json:"textCase,omitempty"` // Text casing applied to the node, default is the original casing.
	Fontsize float64 `json:"fontSize,omitempty"` // Font size in px.
	Fontfamily string `json:"fontFamily,omitempty"` // Font family of text (standard name).
}

// Measurement represents the Measurement schema from the OpenAPI specification
type Measurement struct {
	End MeasurementStartEnd `json:"end"` // The node and side a measurement is pinned to
	Freetext string `json:"freeText,omitempty"` // When manually overridden, the displayed value of the measurement
	Id string `json:"id"`
	Offset interface{} `json:"offset"`
	Start MeasurementStartEnd `json:"start"` // The node and side a measurement is pinned to
}

// VariableCreate represents the VariableCreate schema from the OpenAPI specification
type VariableCreate struct {
	Name string `json:"name"` // The name of this variable.
	Variablecollectionid string `json:"variableCollectionId"` // The variable collection that will contain the variable. You can use the temporary id of a variable collection.
	Action string `json:"action"` // The action to perform for the variable.
	Description string `json:"description,omitempty"` // The description of this variable.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing,omitempty"` // Whether this variable is hidden when publishing the current file as a library.
	Id string `json:"id,omitempty"` // A temporary id for this variable.
	Scopes []string `json:"scopes,omitempty"` // An array of scopes in the UI where this variable is shown. Setting this property will show/hide this variable in the variable picker UI for different fields.
	Codesyntax VariableCodeSyntax `json:"codeSyntax,omitempty"` // An object containing platform-specific code syntax definitions for a variable. All platforms are optional.
	Resolvedtype string `json:"resolvedType"` // The resolved type of the variable.
}

// Action represents the Action schema from the OpenAPI specification
type Action struct {
}

// PrototypeDevice represents the PrototypeDevice schema from the OpenAPI specification
type PrototypeDevice struct {
	Size Size `json:"size,omitempty"` // A width and a height.
	TypeField string `json:"type"`
	Presetidentifier string `json:"presetIdentifier,omitempty"`
	Rotation string `json:"rotation"`
}

// CornerRadiusShapeTraits represents the CornerRadiusShapeTraits schema from the OpenAPI specification
type CornerRadiusShapeTraits struct {
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
}

// HasGeometryTrait represents the HasGeometryTrait schema from the OpenAPI specification
type HasGeometryTrait struct {
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
}

// SolidPaint represents the SolidPaint schema from the OpenAPI specification
type SolidPaint struct {
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this paint
	Color RGBA `json:"color"` // An RGBA color
	TypeField string `json:"type"` // The string literal "SOLID" representing the paint's type. Always check the `type` before reading other properties.
	Visible bool `json:"visible,omitempty"` // Is the paint enabled?
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Overall opacity of paint (colors within the paint can also have opacity values which would blend with this)
}

// WebhookPingPayload represents the WebhookPingPayload schema from the OpenAPI specification
type WebhookPingPayload struct {
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Event_type string `json:"event_type"`
}

// TextPathTypeStyle represents the TextPathTypeStyle schema from the OpenAPI specification
type TextPathTypeStyle struct {
	Isoverrideovertextstyle bool `json:"isOverrideOverTextStyle,omitempty"` // Whether or not this style has overrides over a text style. The possible fields to override are semanticWeight, semanticItalic, and hyperlink. If this is true, then those fields are overrides if present.
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this style
	Fontfamily string `json:"fontFamily,omitempty"` // Font family of text (standard name).
	Fills []interface{} `json:"fills,omitempty"` // An array of fill paints applied to the characters.
	Fontweight float64 `json:"fontWeight,omitempty"` // Numeric font weight.
	Semanticweight string `json:"semanticWeight,omitempty"` // Indicates how the font weight was overridden when there is a text style override.
	Textalignhorizontal string `json:"textAlignHorizontal,omitempty"` // Horizontal text alignment as string enum.
	Textalignvertical string `json:"textAlignVertical,omitempty"` // Vertical text alignment as string enum.
	Fontstyle string `json:"fontStyle,omitempty"` // Describes visual weight or emphasis, such as Bold or Italic.
	Hyperlink Hyperlink `json:"hyperlink,omitempty"` // A link to either a URL or another frame (node) in the document.
	Italic bool `json:"italic,omitempty"` // Whether or not text is italicized.
	Semanticitalic string `json:"semanticItalic,omitempty"` // Indicates how the font style was overridden when there is a text style override.
	Opentypeflags map[string]interface{} `json:"opentypeFlags,omitempty"` // A map of OpenType feature flags to 1 or 0, 1 if it is enabled and 0 if it is disabled. Note that some flags aren't reflected here. For example, SMCP (small caps) is still represented by the `textCase` field.
	Fontpostscriptname string `json:"fontPostScriptName,omitempty"` // PostScript font name.
	Letterspacing float64 `json:"letterSpacing,omitempty"` // Space between characters in px.
	Textcase string `json:"textCase,omitempty"` // Text casing applied to the node, default is the original casing.
	Fontsize float64 `json:"fontSize,omitempty"` // Font size in px.
}

// WebhookFileDeletePayload represents the WebhookFileDeletePayload schema from the OpenAPI specification
type WebhookFileDeletePayload struct {
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Event_type string `json:"event_type"`
	File_key string `json:"file_key"` // The key of the file that was deleted
	File_name string `json:"file_name"` // The name of the file that was deleted
	Triggered_by User `json:"triggered_by"` // A description of a user.
}

// Component represents the Component schema from the OpenAPI specification
type Component struct {
	Key string `json:"key"` // The key of the component
	Name string `json:"name"` // Name of the component
	Remote bool `json:"remote"` // Whether this component is a remote component that doesn't live in this file
	Componentsetid string `json:"componentSetId,omitempty"` // The ID of the component set if the component belongs to one
	Description string `json:"description"` // The description of the component as entered in the editor
	Documentationlinks []DocumentationLink `json:"documentationLinks"` // An array of documentation links attached to this component
}

// MeasurementOffsetOuter represents the MeasurementOffsetOuter schema from the OpenAPI specification
type MeasurementOffsetOuter struct {
	Fixed float64 `json:"fixed"`
	TypeField string `json:"type"`
}

// DevResource represents the DevResource schema from the OpenAPI specification
type DevResource struct {
	Node_id string `json:"node_id"` // The target node to attach the dev resource to.
	Url string `json:"url"` // The URL of the dev resource.
	File_key string `json:"file_key"` // The file key where the dev resource belongs.
	Id string `json:"id"` // Unique identifier of the dev resource
	Name string `json:"name"` // The name of the dev resource.
}

// LibraryAnalyticsVariableUsagesByFile represents the LibraryAnalyticsVariableUsagesByFile schema from the OpenAPI specification
type LibraryAnalyticsVariableUsagesByFile struct {
	File_name string `json:"file_name"` // The name of the file using the library.
	Team_name string `json:"team_name"` // The name of the team the file belongs to.
	Usages float64 `json:"usages"` // The number of times variables from this library are used within the file.
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the file belongs to.
}

// FrameInfo represents the FrameInfo schema from the OpenAPI specification
type FrameInfo struct {
	Pageid string `json:"pageId"` // The ID of the page containing the frame node.
	Pagename string `json:"pageName"` // The name of the page containing the frame node.
	Backgroundcolor string `json:"backgroundColor,omitempty"` // The background color of the frame node.
	Containingcomponentset interface{} `json:"containingComponentSet,omitempty"` // The component set node that contains the frame node.
	Containingstategroup interface{} `json:"containingStateGroup,omitempty"` // Deprecated - Use containingComponentSet instead.
	Name string `json:"name,omitempty"` // The name of the frame node.
	Nodeid string `json:"nodeId,omitempty"` // The ID of the frame node within the file.
}

// MeasurementStartEnd represents the MeasurementStartEnd schema from the OpenAPI specification
type MeasurementStartEnd struct {
	Nodeid string `json:"nodeId"`
	Side string `json:"side"`
}

// InnerShadowEffect represents the InnerShadowEffect schema from the OpenAPI specification
type InnerShadowEffect struct {
	TypeField string `json:"type,omitempty"` // A string literal representing the effect's type. Always check the type before reading other properties.
	Radius float64 `json:"radius"` // Radius of the blur effect (applies to shadows as well)
	Spread float64 `json:"spread,omitempty"` // The distance by which to expand (or contract) the shadow. For drop shadows, a positive `spread` value creates a shadow larger than the node, whereas a negative value creates a shadow smaller than the node. For inner shadows, a positive `spread` value contracts the shadow. Spread values are only accepted on rectangles and ellipses, or on frames, components, and instances with visible fill paints and `clipsContent` enabled. When left unspecified, the default value is 0.
	Visible bool `json:"visible"` // Whether this shadow is visible.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this shadow effect
	Color RGBA `json:"color"` // An RGBA color
	Offset Vector `json:"offset"` // A 2d vector.
}

// VariableData represents the VariableData schema from the OpenAPI specification
type VariableData struct {
	Resolvedtype string `json:"resolvedType,omitempty"` // Defines the types of data a VariableData object can eventually equal
	TypeField string `json:"type,omitempty"` // Defines the types of data a VariableData object can hold
	Value interface{} `json:"value,omitempty"`
}

// ActivityLogUserEntity represents the ActivityLogUserEntity schema from the OpenAPI specification
type ActivityLogUserEntity struct {
	TypeField string `json:"type"` // The type of entity.
	Email string `json:"email"` // Email associated with the user's account.
	Id string `json:"id"` // Unique stable id of the user.
	Name string `json:"name"` // Name of the user.
}

// VariableModeValue represents the VariableModeValue schema from the OpenAPI specification
type VariableModeValue struct {
	Value interface{} `json:"value"` // The value for the variable. The value must match the variable's type. If setting to a variable alias, the alias must resolve to this type.
	Variableid string `json:"variableId"` // The target variable. You can use the temporary id of a variable.
	Modeid string `json:"modeId"` // Must correspond to a mode in the variable collection that contains the target variable.
}

// InstanceSwapPreferredValue represents the InstanceSwapPreferredValue schema from the OpenAPI specification
type InstanceSwapPreferredValue struct {
	TypeField string `json:"type"` // Type of node for this preferred value.
	Key string `json:"key"` // Key of this component or component set.
}

// FlowStartingPoint represents the FlowStartingPoint schema from the OpenAPI specification
type FlowStartingPoint struct {
	Nodeid string `json:"nodeId"` // Unique identifier specifying the frame.
	Name string `json:"name"` // Name of flow.
}

// IsLayerTrait represents the IsLayerTrait schema from the OpenAPI specification
type IsLayerTrait struct {
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
}

// SetVariableModeAction represents the SetVariableModeAction schema from the OpenAPI specification
type SetVariableModeAction struct {
	TypeField string `json:"type"`
	Variablecollectionid string `json:"variableCollectionId,omitempty"`
	Variablemodeid string `json:"variableModeId,omitempty"`
}

// BooleanOperationNode represents the BooleanOperationNode schema from the OpenAPI specification
type BooleanOperationNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "BOOLEAN_OPERATION"
	Booleanoperation string `json:"booleanOperation"` // A string enum indicating the type of boolean operation applied.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
}

// HasTextSublayerTrait represents the HasTextSublayerTrait schema from the OpenAPI specification
type HasTextSublayerTrait struct {
	Characters string `json:"characters"` // Text contained within a text box.
}

// WebhookDevModeStatusUpdatePayload represents the WebhookDevModeStatusUpdatePayload schema from the OpenAPI specification
type WebhookDevModeStatusUpdatePayload struct {
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Related_links []DevResource `json:"related_links"` // An array of related links that have been applied to the layer in the file
	Status string `json:"status"` // The Dev Mode status. Either "NONE", "READY_FOR_DEV", or "COMPLETED"
	Triggered_by User `json:"triggered_by"` // A description of a user.
	Event_type string `json:"event_type"`
	File_key string `json:"file_key"` // The key of the file that was updated
	File_name string `json:"file_name"` // The name of the file that was updated
	Node_id string `json:"node_id"` // The id of the node where the Dev Mode status changed. For example, "43:2"
}

// LibraryAnalyticsStyleActionsByTeam represents the LibraryAnalyticsStyleActionsByTeam schema from the OpenAPI specification
type LibraryAnalyticsStyleActionsByTeam struct {
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the team belongs to.
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
	Team_name string `json:"team_name"` // The name of the team using the library.
}

// PublishedComponentSet represents the PublishedComponentSet schema from the OpenAPI specification
type PublishedComponentSet struct {
	Key string `json:"key"` // The unique identifier for the component set.
	User User `json:"user"` // A description of a user.
	File_key string `json:"file_key"` // The unique identifier of the Figma file that contains the component set.
	Name string `json:"name"` // The name of the component set.
	Node_id string `json:"node_id"` // The unique identifier of the component set node within the Figma file.
	Created_at string `json:"created_at"` // The UTC ISO 8601 time when the component set was created.
	Description string `json:"description"` // The description of the component set as entered by the publisher.
	Updated_at string `json:"updated_at"` // The UTC ISO 8601 time when the component set was last updated.
	Thumbnail_url string `json:"thumbnail_url,omitempty"` // A URL to a thumbnail image of the component set.
	Containing_frame FrameInfo `json:"containing_frame,omitempty"` // Data on the frame a component resides in.
}

// BaseBlurEffect represents the BaseBlurEffect schema from the OpenAPI specification
type BaseBlurEffect struct {
	Visible bool `json:"visible"` // Whether this blur is active.
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this blur effect
	Radius float64 `json:"radius"` // Radius of the blur effect
	TypeField string `json:"type"` // A string literal representing the effect's type. Always check the type before reading other properties.
}

// TextureEffect represents the TextureEffect schema from the OpenAPI specification
type TextureEffect struct {
	Noisesize float64 `json:"noiseSize"` // The size of the texture effect
	Radius float64 `json:"radius"` // The radius of the texture effect
	TypeField string `json:"type"` // The string literal 'TEXTURE' representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether the texture effect is visible.
	Cliptoshape bool `json:"clipToShape"` // Whether the texture is clipped to the shape
}

// NodeAction represents the NodeAction schema from the OpenAPI specification
type NodeAction struct {
	Preservescrollposition bool `json:"preserveScrollPosition,omitempty"` // Whether the scroll offsets of any scrollable elements in the current screen or overlay are preserved when navigating to the destination. This is applicable only if the layout of both the current frame and its destination are the same.
	Resetscrollposition bool `json:"resetScrollPosition,omitempty"` // Whether the scroll offsets of any scrollable elements in the current screen or overlay reset when navigating to the destination. This is applicable only if the layout of both the current frame and its destination are the same.
	Transition interface{} `json:"transition"`
	TypeField string `json:"type"`
	Overlayrelativeposition Vector `json:"overlayRelativePosition,omitempty"` // A 2d vector.
	Resetvideoposition bool `json:"resetVideoPosition,omitempty"` // When true, all videos within the destination frame will reset their memorized playback position to 00:00 before starting to play.
	Destinationid string `json:"destinationId"`
	Navigation string `json:"navigation"` // The method of navigation. The possible values are: - `"NAVIGATE"`: Replaces the current screen with the destination, also closing all overlays. - `"OVERLAY"`: Opens the destination as an overlay on the current screen. - `"SWAP"`: On an overlay, replaces the current (topmost) overlay with the destination. On a top-level frame, behaves the same as `"NAVIGATE"` except that no entry is added to the navigation history. - `"SCROLL_TO"`: Scrolls to the destination on the current screen. - `"CHANGE_TO"`: Changes the closest ancestor instance of source node to the specified variant.
	Resetinteractivecomponents bool `json:"resetInteractiveComponents,omitempty"` // Whether the state of any interactive components in the current screen or overlay reset when navigating to the destination. This is applicable if there are interactive components in the destination frame.
}

// HasMaskTrait represents the HasMaskTrait schema from the OpenAPI specification
type HasMaskTrait struct {
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
}

// RectangularShapeTraits represents the RectangularShapeTraits schema from the OpenAPI specification
type RectangularShapeTraits struct {
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
}

// VariableCollectionCreate represents the VariableCollectionCreate schema from the OpenAPI specification
type VariableCollectionCreate struct {
	Action string `json:"action"` // The action to perform for the variable collection.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing,omitempty"` // Whether this variable collection is hidden when publishing the current file as a library.
	Id string `json:"id,omitempty"` // A temporary id for this variable collection.
	Initialmodeid string `json:"initialModeId,omitempty"` // The initial mode refers to the mode that is created by default. You can set a temporary id here, in order to reference this mode later in this request.
	Name string `json:"name"` // The name of this variable collection.
}

// LayoutGrid represents the LayoutGrid schema from the OpenAPI specification
type LayoutGrid struct {
	Count float64 `json:"count"` // Number of columns or rows
	Sectionsize float64 `json:"sectionSize"` // Width of column grid or height of row grid or square grid spacing.
	Guttersize float64 `json:"gutterSize"` // Spacing in between columns and rows
	Pattern string `json:"pattern"` // Orientation of the grid as a string enum - `COLUMNS`: Vertical grid - `ROWS`: Horizontal grid - `GRID`: Square grid
	Visible bool `json:"visible"` // Is the grid currently visible?
	Alignment string `json:"alignment"` // Positioning of grid as a string enum - `MIN`: Grid starts at the left or top of the frame - `MAX`: Grid starts at the right or bottom of the frame - `STRETCH`: Grid is stretched to fit the frame - `CENTER`: Grid is center aligned
	Offset float64 `json:"offset"` // Spacing before the first column or row
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this layout grid
	Color RGBA `json:"color"` // An RGBA color
}

// ComponentSetNode represents the ComponentSetNode schema from the OpenAPI specification
type ComponentSetNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "COMPONENT_SET"
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
	Componentpropertydefinitions map[string]interface{} `json:"componentPropertyDefinitions,omitempty"` // A mapping of name to `ComponentPropertyDefinition` for every component property on this component. Each property has a type, defaultValue, and other optional values.
}

// LibraryAnalyticsComponentUsagesByAsset represents the LibraryAnalyticsComponentUsagesByAsset schema from the OpenAPI specification
type LibraryAnalyticsComponentUsagesByAsset struct {
	Usages float64 `json:"usages"` // The number of instances of the component within the organization.
	Component_key string `json:"component_key"` // Unique, stable id of the component.
	Component_name string `json:"component_name"` // Name of the component.
	Component_set_key string `json:"component_set_key,omitempty"` // Unique, stable id of the component set that this component belongs to.
	Component_set_name string `json:"component_set_name,omitempty"` // Name of the component set that this component belongs to.
	Files_using float64 `json:"files_using"` // The number of files using the component within the organization.
	Teams_using float64 `json:"teams_using"` // The number of teams using the component within the organization.
}

// DocumentNode represents the DocumentNode schema from the OpenAPI specification
type DocumentNode struct {
	Children []CanvasNode `json:"children"`
	TypeField string `json:"type"`
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
}

// PatternPaint represents the PatternPaint schema from the OpenAPI specification
type PatternPaint struct {
	Sourcenodeid string `json:"sourceNodeId"` // The node id of the source node for the pattern
	Spacing Vector `json:"spacing"` // A 2d vector.
	Tiletype string `json:"tileType"` // The tile type for the pattern
	TypeField string `json:"type"` // The string literal "PATTERN" representing the paint's type. Always check the `type` before reading other properties.
	Verticalalignment string `json:"verticalAlignment"` // The vertical alignment for the pattern
	Horizontalalignment string `json:"horizontalAlignment"` // The horizontal alignment for the pattern
	Scalingfactor float64 `json:"scalingFactor"` // The scaling factor for the pattern
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Overall opacity of paint (colors within the paint can also have opacity values which would blend with this)
	Visible bool `json:"visible,omitempty"` // Is the paint enabled?
}

// LibraryAnalyticsVariableActionsByAsset represents the LibraryAnalyticsVariableActionsByAsset schema from the OpenAPI specification
type LibraryAnalyticsVariableActionsByAsset struct {
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
	Variable_key string `json:"variable_key"` // Unique, stable id of the variable.
	Variable_name string `json:"variable_name"` // The name of the variable.
	Variable_type string `json:"variable_type"` // The type of the variable.
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
	Collection_key string `json:"collection_key"` // Unique, stable id of the collection the variable belongs to.
	Collection_name string `json:"collection_name"` // The name of the collection the variable belongs to.
}

// VariableCollectionDelete represents the VariableCollectionDelete schema from the OpenAPI specification
type VariableCollectionDelete struct {
	Action string `json:"action"` // The action to perform for the variable collection.
	Id string `json:"id"` // The id of the variable collection to delete.
}

// EmbedNode represents the EmbedNode schema from the OpenAPI specification
type EmbedNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "EMBED"
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
}

// PaintOverride represents the PaintOverride schema from the OpenAPI specification
type PaintOverride struct {
	Fills []interface{} `json:"fills,omitempty"` // Paints applied to characters.
	Inheritfillstyleid string `json:"inheritFillStyleId,omitempty"` // ID of style node, if any, that this inherits fill data from.
}

// PaymentInformation represents the PaymentInformation schema from the OpenAPI specification
type PaymentInformation struct {
	Resource_type string `json:"resource_type"` // The type of the resource.
	User_id string `json:"user_id"` // The ID of the user whose payment information was queried. Can be used to verify the validity of a response.
	Date_of_purchase string `json:"date_of_purchase,omitempty"` // The UTC ISO 8601 timestamp indicating when the user purchased the resource. No value is given if the user has never purchased the resource. Note that a value will still be returned if the user had purchased the resource, but no longer has active access to it (e.g. purchase refunded, subscription ended).
	Payment_status PaymentStatus `json:"payment_status"` // An object describing the user's payment status.
	Resource_id string `json:"resource_id"` // The ID of the plugin, widget, or Community file that was queried. Can be used to verify the validity of a response.
}

// MonotoneNoiseEffect represents the MonotoneNoiseEffect schema from the OpenAPI specification
type MonotoneNoiseEffect struct {
	Noisetype string `json:"noiseType"` // The string literal 'MONOTONE' representing the noise type.
	Visible bool `json:"visible"` // Whether the noise effect is visible.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Color RGBA `json:"color"` // An RGBA color
	Density float64 `json:"density"` // The density of the noise effect
	Noisesize float64 `json:"noiseSize"` // The size of the noise effect
	TypeField string `json:"type"` // The string literal 'NOISE' representing the effect's type. Always check the type before reading other properties.
}

// VariableAlias represents the VariableAlias schema from the OpenAPI specification
type VariableAlias struct {
	Id string `json:"id"` // The id of the variable that the current variable is aliased to. This variable can be a local or remote variable, and both can be retrieved via the GET /v1/files/:file_key/variables/local endpoint.
	TypeField string `json:"type"`
}

// TypePropertiesTrait represents the TypePropertiesTrait schema from the OpenAPI specification
type TypePropertiesTrait struct {
	Linetypes []string `json:"lineTypes"` // An array with the same number of elements as lines in the text node, where lines are delimited by newline or paragraph separator characters. Each element in the array corresponds to the list type of a specific line. List types are represented as string enums with one of these possible values: - `NONE`: Not a list item. - `ORDERED`: Text is an ordered list (numbered). - `UNORDERED`: Text is an unordered list (bulleted).
	Style TypeStyle `json:"style"`
	Styleoverridetable map[string]interface{} `json:"styleOverrideTable"` // Map from ID to TypeStyle for looking up style overrides.
	Characterstyleoverrides []float64 `json:"characterStyleOverrides"` // The array corresponds to characters in the text box, where each element references the 'styleOverrideTable' to apply specific styles to each character. The array's length can be less than or equal to the number of characters due to the removal of trailing zeros. Elements with a value of 0 indicate characters that use the default type style. If the array is shorter than the total number of characters, the characters beyond the array's length also use the default style.
	Characters string `json:"characters"` // The raw characters in the text node.
	Layoutversion float64 `json:"layoutVersion,omitempty"` // Internal property, preserved for backward compatibility. Avoid using this value.
	Lineindentations []float64 `json:"lineIndentations"` // An array with the same number of elements as lines in the text node, where lines are delimited by newline or paragraph separator characters. Each element in the array corresponds to the indentation level of a specific line.
}

// User represents the User schema from the OpenAPI specification
type User struct {
	Handle string `json:"handle"` // Name of the user.
	Id string `json:"id"` // Unique stable id of the user.
	Img_url string `json:"img_url"` // URL link to the user's profile image.
}

// Interaction represents the Interaction schema from the OpenAPI specification
type Interaction struct {
	Actions []Action `json:"actions,omitempty"` // The actions that are performed when the trigger is activated.
	Trigger interface{} `json:"trigger"` // The user event that initiates the interaction.
}

// BaseTypeStyle represents the BaseTypeStyle schema from the OpenAPI specification
type BaseTypeStyle struct {
	Textalignhorizontal string `json:"textAlignHorizontal,omitempty"` // Horizontal text alignment as string enum.
	Textalignvertical string `json:"textAlignVertical,omitempty"` // Vertical text alignment as string enum.
	Fontstyle string `json:"fontStyle,omitempty"` // Describes visual weight or emphasis, such as Bold or Italic.
	Hyperlink Hyperlink `json:"hyperlink,omitempty"` // A link to either a URL or another frame (node) in the document.
	Italic bool `json:"italic,omitempty"` // Whether or not text is italicized.
	Semanticitalic string `json:"semanticItalic,omitempty"` // Indicates how the font style was overridden when there is a text style override.
	Opentypeflags map[string]interface{} `json:"opentypeFlags,omitempty"` // A map of OpenType feature flags to 1 or 0, 1 if it is enabled and 0 if it is disabled. Note that some flags aren't reflected here. For example, SMCP (small caps) is still represented by the `textCase` field.
	Fontpostscriptname string `json:"fontPostScriptName,omitempty"` // PostScript font name.
	Letterspacing float64 `json:"letterSpacing,omitempty"` // Space between characters in px.
	Textcase string `json:"textCase,omitempty"` // Text casing applied to the node, default is the original casing.
	Fontsize float64 `json:"fontSize,omitempty"` // Font size in px.
	Fontfamily string `json:"fontFamily,omitempty"` // Font family of text (standard name).
	Fills []interface{} `json:"fills,omitempty"` // An array of fill paints applied to the characters.
	Fontweight float64 `json:"fontWeight,omitempty"` // Numeric font weight.
	Semanticweight string `json:"semanticWeight,omitempty"` // Indicates how the font weight was overridden when there is a text style override.
}

// LibraryAnalyticsComponentActionsByTeam represents the LibraryAnalyticsComponentActionsByTeam schema from the OpenAPI specification
type LibraryAnalyticsComponentActionsByTeam struct {
	Team_name string `json:"team_name"` // The name of the team using the library.
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the team belongs to.
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
}

// StarNode represents the StarNode schema from the OpenAPI specification
type StarNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "STAR"
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
}

// ComponentProperty represents the ComponentProperty schema from the OpenAPI specification
type ComponentProperty struct {
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this component property
	Preferredvalues []InstanceSwapPreferredValue `json:"preferredValues,omitempty"` // Preferred values for this property. Only applicable if type is `INSTANCE_SWAP`.
	TypeField string `json:"type"` // Component property type.
	Value string `json:"value"` // Value of the property for this component instance.
}

// CanvasNode represents the CanvasNode schema from the OpenAPI specification
type CanvasNode struct {
	Prototypestartnodeid string `json:"prototypeStartNodeID"` // Node ID that corresponds to the start frame for prototypes. This is deprecated with the introduction of multiple flows. Please use the `flowStartingPoints` field.
	TypeField string `json:"type"`
	Backgroundcolor RGBA `json:"backgroundColor"` // An RGBA color
	Children []interface{} `json:"children"`
	Flowstartingpoints []FlowStartingPoint `json:"flowStartingPoints"` // An array of flow starting points sorted by its position in the prototype settings panel.
	Measurements []Measurement `json:"measurements,omitempty"`
	Prototypebackgrounds []RGBA `json:"prototypeBackgrounds,omitempty"` // The background color of the prototype (currently only supports a single solid color paint).
	Prototypedevice PrototypeDevice `json:"prototypeDevice"` // The device used to view a prototype.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
}

// ActivityLogFileRepoEntity represents the ActivityLogFileRepoEntity schema from the OpenAPI specification
type ActivityLogFileRepoEntity struct {
	Id string `json:"id"` // Unique identifier of the file branch.
	Main_file_key string `json:"main_file_key"` // Key of the main file.
	Name string `json:"name"` // Name of the file.
	TypeField string `json:"type"` // The type of entity.
}

// Style represents the Style schema from the OpenAPI specification
type Style struct {
	Description string `json:"description"` // Description of the style
	Key string `json:"key"` // The key of the style
	Name string `json:"name"` // Name of the style
	Remote bool `json:"remote"` // Whether this style is a remote style that doesn't live in this file
	Styletype string `json:"styleType"` // The type of style
}

// BaseShadowEffect represents the BaseShadowEffect schema from the OpenAPI specification
type BaseShadowEffect struct {
	Color RGBA `json:"color"` // An RGBA color
	Offset Vector `json:"offset"` // A 2d vector.
	Radius float64 `json:"radius"` // Radius of the blur effect (applies to shadows as well)
	Spread float64 `json:"spread,omitempty"` // The distance by which to expand (or contract) the shadow. For drop shadows, a positive `spread` value creates a shadow larger than the node, whereas a negative value creates a shadow smaller than the node. For inner shadows, a positive `spread` value contracts the shadow. Spread values are only accepted on rectangles and ellipses, or on frames, components, and instances with visible fill paints and `clipsContent` enabled. When left unspecified, the default value is 0.
	Visible bool `json:"visible"` // Whether this shadow is visible.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this shadow effect
}

// LibraryItemData represents the LibraryItemData schema from the OpenAPI specification
type LibraryItemData struct {
	Key string `json:"key"` // Unique identifier for the library item
	Name string `json:"name"` // Name of the library item
}

// WebhookV2RequestInfo represents the WebhookV2RequestInfo schema from the OpenAPI specification
type WebhookV2RequestInfo struct {
	Endpoint string `json:"endpoint"` // The actual endpoint the request was sent to
	Id string `json:"id"` // The ID of the webhook
	Payload map[string]interface{} `json:"payload"` // The contents of the request that was sent to the endpoint
	Sent_at string `json:"sent_at"` // UTC ISO 8601 timestamp of when the request was sent
}

// FrameNode represents the FrameNode schema from the OpenAPI specification
type FrameNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "FRAME"
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// HasExportSettingsTrait represents the HasExportSettingsTrait schema from the OpenAPI specification
type HasExportSettingsTrait struct {
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
}

// ErrorResponsePayloadWithErrMessage represents the ErrorResponsePayloadWithErrMessage schema from the OpenAPI specification
type ErrorResponsePayloadWithErrMessage struct {
	Err string `json:"err"` // A string describing the error
	Status float64 `json:"status"` // Status code
}

// PublishedVariableCollection represents the PublishedVariableCollection schema from the OpenAPI specification
type PublishedVariableCollection struct {
	Id string `json:"id"` // The unique identifier of this variable collection.
	Key string `json:"key"` // The key of this variable collection.
	Name string `json:"name"` // The name of this variable collection.
	Subscribed_id string `json:"subscribed_id"` // The ID of the variable collection that is used by subscribing files. This ID changes every time the variable collection is modified and published.
	Updatedat string `json:"updatedAt"` // The UTC ISO 8601 time at which the variable collection was last updated. This timestamp will change any time a variable in the collection is changed.
}

// SimpleTransition represents the SimpleTransition schema from the OpenAPI specification
type SimpleTransition struct {
	Duration float64 `json:"duration"` // The duration of the transition in milliseconds.
	Easing Easing `json:"easing"` // Describes an easing curve.
	TypeField string `json:"type"`
}

// ProgressiveBlurEffect represents the ProgressiveBlurEffect schema from the OpenAPI specification
type ProgressiveBlurEffect struct {
	Blurtype string `json:"blurType"` // The string literal 'PROGRESSIVE' representing the blur type. Always check the blurType before reading other properties.
	Endoffset Vector `json:"endOffset"` // A 2d vector.
	Startoffset Vector `json:"startOffset"` // A 2d vector.
	Startradius float64 `json:"startRadius"` // The starting radius of the progressive blur
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this blur effect
	Radius float64 `json:"radius"` // Radius of the blur effect
	TypeField string `json:"type"` // A string literal representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether this blur is active.
}

// RegularPolygonNode represents the RegularPolygonNode schema from the OpenAPI specification
type RegularPolygonNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "REGULAR_POLYGON"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
}

// ActivityLogWorkspaceEntity represents the ActivityLogWorkspaceEntity schema from the OpenAPI specification
type ActivityLogWorkspaceEntity struct {
	Name string `json:"name"` // Name of the workspace.
	TypeField string `json:"type"` // The type of entity.
	Id string `json:"id"` // Unique identifier of the workspace.
}

// Reaction represents the Reaction schema from the OpenAPI specification
type Reaction struct {
	Created_at string `json:"created_at"` // The UTC ISO 8601 time at which the reaction was left.
	Emoji string `json:"emoji"` // The emoji type of reaction as shortcode (e.g. `:heart:`, `:+1::skin-tone-2:`). The list of accepted emoji shortcodes can be found in [this file](https://raw.githubusercontent.com/missive/emoji-mart/main/packages/emoji-mart-data/sets/14/native.json) under the top-level emojis and aliases fields, with optional skin tone modifiers when applicable.
	User User `json:"user"` // A description of a user.
}

// DropShadowEffect represents the DropShadowEffect schema from the OpenAPI specification
type DropShadowEffect struct {
	Showshadowbehindnode bool `json:"showShadowBehindNode"` // Whether to show the shadow behind translucent or transparent pixels
	TypeField string `json:"type"` // A string literal representing the effect's type. Always check the type before reading other properties.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this shadow effect
	Color RGBA `json:"color"` // An RGBA color
	Offset Vector `json:"offset"` // A 2d vector.
	Radius float64 `json:"radius"` // Radius of the blur effect (applies to shadows as well)
	Spread float64 `json:"spread,omitempty"` // The distance by which to expand (or contract) the shadow. For drop shadows, a positive `spread` value creates a shadow larger than the node, whereas a negative value creates a shadow smaller than the node. For inner shadows, a positive `spread` value contracts the shadow. Spread values are only accepted on rectangles and ellipses, or on frames, components, and instances with visible fill paints and `clipsContent` enabled. When left unspecified, the default value is 0.
	Visible bool `json:"visible"` // Whether this shadow is visible.
}

// TransformGroupNode represents the TransformGroupNode schema from the OpenAPI specification
type TransformGroupNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "TRANSFORM_GROUP"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// WebhookBasePayload represents the WebhookBasePayload schema from the OpenAPI specification
type WebhookBasePayload struct {
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
}

// DirectionalTransition represents the DirectionalTransition schema from the OpenAPI specification
type DirectionalTransition struct {
	Direction string `json:"direction"`
	Duration float64 `json:"duration"` // The duration of the transition in milliseconds.
	Easing Easing `json:"easing"` // Describes an easing curve.
	Matchlayers bool `json:"matchLayers,omitempty"` // When the transition `type` is `"SMART_ANIMATE"` or when `matchLayers` is `true`, then the transition will be performed using smart animate, which attempts to match corresponding layers an interpolate other properties during the animation.
	TypeField string `json:"type"`
}

// HasFramePropertiesTrait represents the HasFramePropertiesTrait schema from the OpenAPI specification
type HasFramePropertiesTrait struct {
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
}

// TableCellNode represents the TableCellNode schema from the OpenAPI specification
type TableCellNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "TABLE_CELL"
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Characters string `json:"characters"` // Text contained within a text box.
}

// TextNode represents the TextNode schema from the OpenAPI specification
type TextNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "TEXT"
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Characters string `json:"characters"` // The raw characters in the text node.
	Layoutversion float64 `json:"layoutVersion,omitempty"` // Internal property, preserved for backward compatibility. Avoid using this value.
	Lineindentations []float64 `json:"lineIndentations"` // An array with the same number of elements as lines in the text node, where lines are delimited by newline or paragraph separator characters. Each element in the array corresponds to the indentation level of a specific line.
	Linetypes []string `json:"lineTypes"` // An array with the same number of elements as lines in the text node, where lines are delimited by newline or paragraph separator characters. Each element in the array corresponds to the list type of a specific line. List types are represented as string enums with one of these possible values: - `NONE`: Not a list item. - `ORDERED`: Text is an ordered list (numbered). - `UNORDERED`: Text is an unordered list (bulleted).
	Style TypeStyle `json:"style"`
	Styleoverridetable map[string]interface{} `json:"styleOverrideTable"` // Map from ID to TypeStyle for looking up style overrides.
	Characterstyleoverrides []float64 `json:"characterStyleOverrides"` // The array corresponds to characters in the text box, where each element references the 'styleOverrideTable' to apply specific styles to each character. The array's length can be less than or equal to the number of characters due to the removal of trailing zeros. Elements with a value of 0 indicate characters that use the default type style. If the array is shorter than the total number of characters, the characters beyond the array's length also use the default style.
}

// Size represents the Size schema from the OpenAPI specification
type Size struct {
	Height float64 `json:"height"` // the height of a size.
	Width float64 `json:"width"` // The width of a size.
}

// ActivityLog represents the ActivityLog schema from the OpenAPI specification
type ActivityLog struct {
	Action map[string]interface{} `json:"action"` // The task or activity the actor performed.
	Actor map[string]interface{} `json:"actor"` // The user who performed the action.
	Context map[string]interface{} `json:"context"` // Contextual information about the event.
	Entity interface{} `json:"entity"` // The resource the actor took the action on. It can be a user, file, project or other resource types.
	Id string `json:"id"` // The ID of the event.
	Timestamp float64 `json:"timestamp"` // The timestamp of the event in seconds since the Unix epoch.
}

// WashiTapeNode represents the WashiTapeNode schema from the OpenAPI specification
type WashiTapeNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "WASHI_TAPE"
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
}

// ShapeWithTextNode represents the ShapeWithTextNode schema from the OpenAPI specification
type ShapeWithTextNode struct {
	Shapetype string `json:"shapeType"` // Geometric shape type.
	TypeField string `json:"type"` // The type of this node, represented by the string literal "SHAPE_WITH_TEXT"
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Characters string `json:"characters"` // Text contained within a text box.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
}

// Expression represents the Expression schema from the OpenAPI specification
type Expression struct {
	Expressionarguments []VariableData `json:"expressionArguments"`
	Expressionfunction string `json:"expressionFunction"` // Defines the list of operators available to use in an Expression.
}

// Project represents the Project schema from the OpenAPI specification
type Project struct {
	Id string `json:"id"` // The ID of the project.
	Name string `json:"name"` // The name of the project.
}

// CommentFragment represents the CommentFragment schema from the OpenAPI specification
type CommentFragment struct {
	Mention string `json:"mention,omitempty"` // User id that is set if a fragment refers to a user mention
	Text string `json:"text,omitempty"` // Comment text that is set if a fragment is text based
}

// WidgetNode represents the WidgetNode schema from the OpenAPI specification
type WidgetNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "WIDGET"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
}

// ImageFilters represents the ImageFilters schema from the OpenAPI specification
type ImageFilters struct {
	Shadows float64 `json:"shadows,omitempty"`
	Temperature float64 `json:"temperature,omitempty"`
	Tint float64 `json:"tint,omitempty"`
	Contrast float64 `json:"contrast,omitempty"`
	Exposure float64 `json:"exposure,omitempty"`
	Highlights float64 `json:"highlights,omitempty"`
	Saturation float64 `json:"saturation,omitempty"`
}

// Overrides represents the Overrides schema from the OpenAPI specification
type Overrides struct {
	Overriddenfields []string `json:"overriddenFields"` // An array of properties.
	Id string `json:"id"` // A unique ID for a node.
}

// Region represents the Region schema from the OpenAPI specification
type Region struct {
	Comment_pin_corner string `json:"comment_pin_corner,omitempty"` // The corner of the comment region to pin to the node's corner as a string enum.
	Region_height float64 `json:"region_height"` // The height of the comment region. Must be greater than 0.
	Region_width float64 `json:"region_width"` // The width of the comment region. Must be greater than 0.
	X float64 `json:"x"` // X coordinate of the position.
	Y float64 `json:"y"` // Y coordinate of the position.
}

// Version represents the Version schema from the OpenAPI specification
type Version struct {
	Thumbnail_url string `json:"thumbnail_url,omitempty"` // A URL to a thumbnail image of the file version.
	User User `json:"user"` // A description of a user.
	Created_at string `json:"created_at"` // The UTC ISO 8601 time at which the version was created
	Description string `json:"description"` // The description of the version as entered in the editor
	Id string `json:"id"` // Unique identifier for version
	Label string `json:"label"` // The label given to the version in the editor
}

// UpdateMediaRuntimeAction represents the UpdateMediaRuntimeAction schema from the OpenAPI specification
type UpdateMediaRuntimeAction struct {
}

// OnKeyDownTrigger represents the OnKeyDownTrigger schema from the OpenAPI specification
type OnKeyDownTrigger struct {
	Keycodes []float64 `json:"keyCodes"`
	TypeField string `json:"type"`
	Device string `json:"device"`
}

// AnnotationsTrait represents the AnnotationsTrait schema from the OpenAPI specification
type AnnotationsTrait struct {
}

// VariableModeCreate represents the VariableModeCreate schema from the OpenAPI specification
type VariableModeCreate struct {
	Action string `json:"action"` // The action to perform for the variable mode.
	Id string `json:"id,omitempty"` // A temporary id for this variable mode.
	Name string `json:"name"` // The name of this variable mode.
	Variablecollectionid string `json:"variableCollectionId"` // The variable collection that will contain the mode. You can use the temporary id of a variable collection.
}

// FrameTraits represents the FrameTraits schema from the OpenAPI specification
type FrameTraits struct {
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// ComponentNode represents the ComponentNode schema from the OpenAPI specification
type ComponentNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "COMPONENT"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
	Componentpropertydefinitions map[string]interface{} `json:"componentPropertyDefinitions,omitempty"` // A mapping of name to `ComponentPropertyDefinition` for every component property on this component. Each property has a type, defaultValue, and other optional values.
}

// ActivityLogPluginEntity represents the ActivityLogPluginEntity schema from the OpenAPI specification
type ActivityLogPluginEntity struct {
	Editor_type string `json:"editor_type"` // Indicates if the object is a plugin is available on Figma Design or FigJam.
	Id string `json:"id"` // Unique identifier of the plugin.
	Name string `json:"name"` // Name of the plugin.
	TypeField string `json:"type"` // The type of entity.
}

// LibraryAnalyticsStyleUsagesByFile represents the LibraryAnalyticsStyleUsagesByFile schema from the OpenAPI specification
type LibraryAnalyticsStyleUsagesByFile struct {
	File_name string `json:"file_name"` // The name of the file using the library.
	Team_name string `json:"team_name"` // The name of the team the file belongs to.
	Usages float64 `json:"usages"` // The number of times styles from this library are used within the file.
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the file belongs to.
}

// ErrorResponsePayloadWithErrorBoolean represents the ErrorResponsePayloadWithErrorBoolean schema from the OpenAPI specification
type ErrorResponsePayloadWithErrorBoolean struct {
	ErrorField bool `json:"error"` // For erroneous requests, this value is always `true`.
	Message string `json:"message"` // A string describing the error
	Status float64 `json:"status"` // Status code
}

// LocalVariableCollection represents the LocalVariableCollection schema from the OpenAPI specification
type LocalVariableCollection struct {
	Key string `json:"key"` // The key of this variable collection.
	Modes []map[string]interface{} `json:"modes"` // The modes of this variable collection.
	Name string `json:"name"` // The name of this variable collection.
	Remote bool `json:"remote"` // Whether this variable collection is remote.
	Variableids []string `json:"variableIds"` // The ids of the variables in the collection. Note that the order of these variables is roughly the same as what is shown in Figma Design, however it does not account for groups. As a result, the order of these variables may not exactly reflect the exact ordering and grouping shown in the authoring UI.
	Defaultmodeid string `json:"defaultModeId"` // The id of the default mode.
	Hiddenfrompublishing bool `json:"hiddenFromPublishing"` // Whether this variable collection is hidden when publishing the current file as a library.
	Id string `json:"id"` // The unique identifier of this variable collection.
}

// DuotoneNoiseEffect represents the DuotoneNoiseEffect schema from the OpenAPI specification
type DuotoneNoiseEffect struct {
	Noisetype string `json:"noiseType"` // The string literal 'DUOTONE' representing the noise type.
	Secondarycolor RGBA `json:"secondaryColor"` // An RGBA color
	TypeField string `json:"type"` // The string literal 'NOISE' representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether the noise effect is visible.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Color RGBA `json:"color"` // An RGBA color
	Density float64 `json:"density"` // The density of the noise effect
	Noisesize float64 `json:"noiseSize"` // The size of the noise effect
}

// ActivityLogOrgEntity represents the ActivityLogOrgEntity schema from the OpenAPI specification
type ActivityLogOrgEntity struct {
	Id string `json:"id"` // Unique identifier of the organization.
	Name string `json:"name"` // Name of the organization.
	TypeField string `json:"type"` // The type of entity.
}

// InstanceNode represents the InstanceNode schema from the OpenAPI specification
type InstanceNode struct {
	Componentproperties map[string]interface{} `json:"componentProperties,omitempty"` // A mapping of name to `ComponentProperty` for all component properties on this instance. Each property has a type, value, and other optional values.
	Exposedinstances []string `json:"exposedInstances,omitempty"` // IDs of instances that have been exposed to this node's level.
	Isexposedinstance bool `json:"isExposedInstance,omitempty"` // If true, this node has been marked as exposed to its containing component or component set.
	Overrides []Overrides `json:"overrides"` // An array of all of the fields directly overridden on this instance. Inherited overrides are not included.
	TypeField string `json:"type"` // The type of this node, represented by the string literal "INSTANCE"
	Componentid string `json:"componentId"` // ID of component that this instance came from.
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// DevStatusTrait represents the DevStatusTrait schema from the OpenAPI specification
type DevStatusTrait struct {
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// VariableModeDelete represents the VariableModeDelete schema from the OpenAPI specification
type VariableModeDelete struct {
	Id string `json:"id"` // The id of the variable mode to delete.
	Action string `json:"action"` // The action to perform for the variable mode.
}

// ResponseCursor represents the ResponseCursor schema from the OpenAPI specification
type ResponseCursor struct {
	After float64 `json:"after,omitempty"`
	Before float64 `json:"before,omitempty"`
}

// IndividualStrokesTrait represents the IndividualStrokesTrait schema from the OpenAPI specification
type IndividualStrokesTrait struct {
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
}

// VariableModeUpdate represents the VariableModeUpdate schema from the OpenAPI specification
type VariableModeUpdate struct {
	Variablecollectionid string `json:"variableCollectionId"` // The variable collection that contains the mode.
	Action string `json:"action"` // The action to perform for the variable mode.
	Id string `json:"id"` // The id of the variable mode to update.
	Name string `json:"name,omitempty"` // The name of this variable mode.
}

// WebhookFileVersionUpdatePayload represents the WebhookFileVersionUpdatePayload schema from the OpenAPI specification
type WebhookFileVersionUpdatePayload struct {
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Created_at string `json:"created_at"` // UTC ISO 8601 timestamp of when the version was created
	Description string `json:"description,omitempty"` // Description of the version in the version history
	Event_type string `json:"event_type"`
	File_key string `json:"file_key"` // The key of the file that was updated
	File_name string `json:"file_name"` // The name of the file that was updated
	Triggered_by User `json:"triggered_by"` // A description of a user.
	Version_id string `json:"version_id"` // ID of the published version
}

// ConditionalAction represents the ConditionalAction schema from the OpenAPI specification
type ConditionalAction struct {
	Conditionalblocks []ConditionalBlock `json:"conditionalBlocks"`
	TypeField string `json:"type"`
}

// VariableCodeSyntax represents the VariableCodeSyntax schema from the OpenAPI specification
type VariableCodeSyntax struct {
	Android string `json:"ANDROID,omitempty"`
	Web string `json:"WEB,omitempty"`
	Ios string `json:"iOS,omitempty"`
}

// VariableDelete represents the VariableDelete schema from the OpenAPI specification
type VariableDelete struct {
	Id string `json:"id"` // The id of the variable to delete.
	Action string `json:"action"` // The action to perform for the variable.
}

// Vector represents the Vector schema from the OpenAPI specification
type Vector struct {
	Y float64 `json:"y"` // Y coordinate of the vector.
	X float64 `json:"x"` // X coordinate of the vector.
}

// ComponentPropertyDefinition represents the ComponentPropertyDefinition schema from the OpenAPI specification
type ComponentPropertyDefinition struct {
	TypeField string `json:"type"` // Component property type.
	Variantoptions []string `json:"variantOptions,omitempty"` // All possible values for this property. Only exists on VARIANT properties.
	Defaultvalue string `json:"defaultValue"` // Initial value of this property for instances.
	Preferredvalues []InstanceSwapPreferredValue `json:"preferredValues,omitempty"` // Preferred values for this property. Only applicable if type is `INSTANCE_SWAP`.
}

// ComponentPropertiesTrait represents the ComponentPropertiesTrait schema from the OpenAPI specification
type ComponentPropertiesTrait struct {
	Componentpropertydefinitions map[string]interface{} `json:"componentPropertyDefinitions,omitempty"` // A mapping of name to `ComponentPropertyDefinition` for every component property on this component. Each property has a type, defaultValue, and other optional values.
}

// SliceNode represents the SliceNode schema from the OpenAPI specification
type SliceNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "SLICE"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
}

// AfterTimeoutTrigger represents the AfterTimeoutTrigger schema from the OpenAPI specification
type AfterTimeoutTrigger struct {
	Timeout float64 `json:"timeout"`
	TypeField string `json:"type"`
}

// SetVariableAction represents the SetVariableAction schema from the OpenAPI specification
type SetVariableAction struct {
	Variableid string `json:"variableId"`
	Variablevalue VariableData `json:"variableValue,omitempty"` // A value to set a variable to during prototyping.
	TypeField string `json:"type"`
}

// WebhookV2 represents the WebhookV2 schema from the OpenAPI specification
type WebhookV2 struct {
	Team_id string `json:"team_id"` // The team id you are subscribed to for updates. This is deprecated, use context and context_id instead
	Context_id string `json:"context_id"` // The ID of the context this webhook is attached to
	Event_type string `json:"event_type"` // An enum representing the possible events that a webhook can subscribe to
	Context string `json:"context"` // The type of context this webhook is attached to. The value will be "PROJECT", "TEAM", or "FILE"
	Description string `json:"description"` // Optional user-provided description or name for the webhook. This is provided to help make maintaining a number of webhooks more convenient. Max length 140 characters.
	Plan_api_id string `json:"plan_api_id"` // The plan API ID of the team or organization where this webhook was created
	Status string `json:"status"` // An enum representing the possible statuses you can set a webhook to: - `ACTIVE`: The webhook is healthy and receive all events - `PAUSED`: The webhook is paused and will not receive any events
	Client_id string `json:"client_id"` // The client ID of the OAuth application that registered this webhook, if any
	Endpoint string `json:"endpoint"` // The endpoint that will be hit when the webhook is triggered
	Id string `json:"id"` // The ID of the webhook
	Passcode string `json:"passcode"` // The passcode that will be passed back to the webhook endpoint. For security, when using the GET endpoints, the value is an empty string
}

// ActivityLogWidgetEntity represents the ActivityLogWidgetEntity schema from the OpenAPI specification
type ActivityLogWidgetEntity struct {
	Id string `json:"id"` // Unique identifier of the widget.
	Name string `json:"name"` // Name of the widget.
	TypeField string `json:"type"` // The type of entity.
	Editor_type string `json:"editor_type"` // Indicates if the object is a widget available on Figma Design or FigJam.
}

// TextPathNode represents the TextPathNode schema from the OpenAPI specification
type TextPathNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "TEXT_PATH"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Styleoverridetable map[string]interface{} `json:"styleOverrideTable"` // Map from ID to TextPathTypeStyle for looking up style overrides.
	Characterstyleoverrides []float64 `json:"characterStyleOverrides"` // The array corresponds to characters in the text box, where each element references the 'styleOverrideTable' to apply specific styles to each character. The array's length can be less than or equal to the number of characters due to the removal of trailing zeros. Elements with a value of 0 indicate characters that use the default type style. If the array is shorter than the total number of characters, the characters beyond the array's length also use the default style.
	Characters string `json:"characters"` // The raw characters in the text path node.
	Layoutversion float64 `json:"layoutVersion,omitempty"` // Internal property, preserved for backward compatibility. Avoid using this value.
	Style TextPathTypeStyle `json:"style"`
}

// WebhookFileUpdatePayload represents the WebhookFileUpdatePayload schema from the OpenAPI specification
type WebhookFileUpdatePayload struct {
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	File_key string `json:"file_key"` // The key of the file that was updated
	File_name string `json:"file_name"` // The name of the file that was updated
	Event_type string `json:"event_type"`
}

// FrameOffsetRegion represents the FrameOffsetRegion schema from the OpenAPI specification
type FrameOffsetRegion struct {
	Comment_pin_corner string `json:"comment_pin_corner,omitempty"` // The corner of the comment region to pin to the node's corner as a string enum.
	Node_id string `json:"node_id"` // Unique id specifying the frame.
	Node_offset Vector `json:"node_offset"` // A 2d vector.
	Region_height float64 `json:"region_height"` // The height of the comment region. Must be greater than 0.
	Region_width float64 `json:"region_width"` // The width of the comment region. Must be greater than 0.
}

// ConditionalBlock represents the ConditionalBlock schema from the OpenAPI specification
type ConditionalBlock struct {
	Actions []Action `json:"actions"`
	Condition VariableData `json:"condition,omitempty"` // A value to set a variable to during prototyping.
}

// ImagePaint represents the ImagePaint schema from the OpenAPI specification
type ImagePaint struct {
	Imagetransform [][]float64 `json:"imageTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Rotation float64 `json:"rotation,omitempty"` // Image rotation, in degrees.
	Scalemode string `json:"scaleMode"` // Image scaling mode.
	Scalingfactor float64 `json:"scalingFactor,omitempty"` // Amount image is scaled by in tiling, only present if scaleMode is `TILE`.
	TypeField string `json:"type"` // The string literal "IMAGE" representing the paint's type. Always check the `type` before reading other properties.
	Filters ImageFilters `json:"filters,omitempty"` // Image filters to apply to the node.
	Gifref string `json:"gifRef,omitempty"` // A reference to an animated GIF embedded in this node. To download the image using this reference, use the `GET file images` endpoint to retrieve the mapping from image references to image URLs.
	Imageref string `json:"imageRef"` // A reference to an image embedded in this node. To download the image using this reference, use the `GET file images` endpoint to retrieve the mapping from image references to image URLs.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Overall opacity of paint (colors within the paint can also have opacity values which would blend with this)
	Visible bool `json:"visible,omitempty"` // Is the paint enabled?
}

// HasChildrenTrait represents the HasChildrenTrait schema from the OpenAPI specification
type HasChildrenTrait struct {
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
}

// WebhookV2Request represents the WebhookV2Request schema from the OpenAPI specification
type WebhookV2Request struct {
	Response_info WebhookV2ResponseInfo `json:"response_info"` // Information regarding the reply sent back from a webhook endpoint
	Webhook_id string `json:"webhook_id"` // The ID of the webhook the requests were sent to
	Error_msg string `json:"error_msg"` // Error message for this request. NULL if no error occurred
	Request_info WebhookV2RequestInfo `json:"request_info"` // Information regarding the request sent to a webhook endpoint
}

// SectionNode represents the SectionNode schema from the OpenAPI specification
type SectionNode struct {
	Sectioncontentshidden bool `json:"sectionContentsHidden"` // Whether the contents of the section are visible
	TypeField string `json:"type"` // The type of this node, represented by the string literal "SECTION"
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// Rectangle represents the Rectangle schema from the OpenAPI specification
type Rectangle struct {
	Height float64 `json:"height"` // Height of the rectangle.
	Width float64 `json:"width"` // Width of the rectangle.
	X float64 `json:"x"` // X coordinate of top left corner of the rectangle.
	Y float64 `json:"y"` // Y coordinate of top left corner of the rectangle.
}

// BaseNoiseEffect represents the BaseNoiseEffect schema from the OpenAPI specification
type BaseNoiseEffect struct {
	TypeField string `json:"type"` // The string literal 'NOISE' representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether the noise effect is visible.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Color RGBA `json:"color"` // An RGBA color
	Density float64 `json:"density"` // The density of the noise effect
	Noisesize float64 `json:"noiseSize"` // The size of the noise effect
}

// ActivityLogFileEntity represents the ActivityLogFileEntity schema from the OpenAPI specification
type ActivityLogFileEntity struct {
	Editor_type string `json:"editor_type"` // Indicates if the object is a file on Figma Design or FigJam.
	Key string `json:"key"` // Unique identifier of the file.
	Link_access string `json:"link_access"` // Access policy for users who have the link to the file.
	Name string `json:"name"` // Name of the file.
	Proto_link_access string `json:"proto_link_access"` // Access policy for users who have the link to the file's prototype.
	TypeField string `json:"type"` // The type of entity.
}

// GradientPaint represents the GradientPaint schema from the OpenAPI specification
type GradientPaint struct {
	Gradienthandlepositions []Vector `json:"gradientHandlePositions"` // This field contains three vectors, each of which are a position in normalized object space (normalized object space is if the top left corner of the bounding box of the object is (0, 0) and the bottom right is (1,1)). The first position corresponds to the start of the gradient (value 0 for the purposes of calculating gradient stops), the second position is the end of the gradient (value 1), and the third handle position determines the width of the gradient.
	Gradientstops []ColorStop `json:"gradientStops"` // Positions of key points along the gradient axis with the colors anchored there. Colors along the gradient are interpolated smoothly between neighboring gradient stops.
	TypeField string `json:"type"` // The string literal representing the paint's type. Always check the `type` before reading other properties.
	Visible bool `json:"visible,omitempty"` // Is the paint enabled?
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Overall opacity of paint (colors within the paint can also have opacity values which would blend with this)
}

// FrameOffset represents the FrameOffset schema from the OpenAPI specification
type FrameOffset struct {
	Node_id string `json:"node_id"` // Unique id specifying the frame.
	Node_offset Vector `json:"node_offset"` // A 2d vector.
}

// LibraryAnalyticsVariableActionsByTeam represents the LibraryAnalyticsVariableActionsByTeam schema from the OpenAPI specification
type LibraryAnalyticsVariableActionsByTeam struct {
	Workspace_name string `json:"workspace_name,omitempty"` // The name of the workspace that the team belongs to.
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
	Team_name string `json:"team_name"` // The name of the team using the library.
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
}

// ColorStop represents the ColorStop schema from the OpenAPI specification
type ColorStop struct {
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular gradient stop
	Color RGBA `json:"color"` // An RGBA color
	Position float64 `json:"position"` // Value between 0 and 1 representing position along gradient axis.
}

// GroupNode represents the GroupNode schema from the OpenAPI specification
type GroupNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "GROUP"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Children []interface{} `json:"children"` // An array of nodes that are direct children of this node
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutgrids []LayoutGrid `json:"layoutGrids,omitempty"` // An array of layout grids attached to this node (see layout grids section for more details). GROUP nodes do not have this attribute
	Itemreversezindex bool `json:"itemReverseZIndex,omitempty"` // Determines the canvas stacking order of layers in this frame. When true, the first layer will be draw on top. This property is only applicable for auto-layout frames.
	Counteraxisaligncontent string `json:"counterAxisAlignContent,omitempty"` // Determines how the auto-layout frame’s wrapped tracks should be aligned in the counter axis direction. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`.
	Clipscontent bool `json:"clipsContent"` // Whether or not this node clip content outside of its bounds
	Counteraxissizingmode string `json:"counterAxisSizingMode,omitempty"` // Whether the counter axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Overflowdirection string `json:"overflowDirection,omitempty"` // Whether a node has primary axis scrolling, horizontal or vertical.
	Backgroundcolor RGBA `json:"backgroundColor,omitempty"` // An RGBA color
	Layoutmode string `json:"layoutMode,omitempty"` // Whether this layer uses auto-layout to position its children.
	Paddingtop float64 `json:"paddingTop,omitempty"` // The padding between the top border of the frame and its children. This property is only applicable for auto-layout frames.
	Primaryaxissizingmode string `json:"primaryAxisSizingMode,omitempty"` // Whether the primary axis has a fixed length (determined by the user) or an automatic length (determined by the layout engine). This property is only applicable for auto-layout frames.
	Background []interface{} `json:"background,omitempty"` // Background of the node. This is deprecated, as backgrounds for frames are now in the `fills` field.
	Layoutwrap string `json:"layoutWrap,omitempty"` // Whether this auto-layout frame has wrapping enabled.
	Paddingbottom float64 `json:"paddingBottom,omitempty"` // The padding between the bottom border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisspacing float64 `json:"counterAxisSpacing,omitempty"` // The distance between wrapped tracks of an auto-layout frame. This property is only applicable for auto-layout frames with `layoutWrap: "WRAP"`
	Itemspacing float64 `json:"itemSpacing,omitempty"` // The distance between children of the frame. Can be negative. This property is only applicable for auto-layout frames.
	Paddingright float64 `json:"paddingRight,omitempty"` // The padding between the right border of the frame and its children. This property is only applicable for auto-layout frames.
	Strokesincludedinlayout bool `json:"strokesIncludedInLayout,omitempty"` // Determines whether strokes are included in layout calculations. When true, auto-layout frames behave like css "box-sizing: border-box". This property is only applicable for auto-layout frames.
	Primaryaxisalignitems string `json:"primaryAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the primary axis direction. This property is only applicable for auto-layout frames.
	Paddingleft float64 `json:"paddingLeft,omitempty"` // The padding between the left border of the frame and its children. This property is only applicable for auto-layout frames.
	Counteraxisalignitems string `json:"counterAxisAlignItems,omitempty"` // Determines how the auto-layout frame's children should be aligned in the counter axis direction. This property is only applicable for auto-layout frames.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Individualstrokeweights StrokeWeights `json:"individualStrokeWeights,omitempty"` // Individual stroke weights
	Devstatus map[string]interface{} `json:"devStatus,omitempty"` // Represents whether or not a node has a particular handoff (or dev) status applied to it.
}

// WebhookV2ResponseInfo represents the WebhookV2ResponseInfo schema from the OpenAPI specification
type WebhookV2ResponseInfo struct {
	Received_at string `json:"received_at"` // UTC ISO 8601 timestamp of when the response was received
	Status string `json:"status"` // HTTP status code of the response
}

// PublishedVariable represents the PublishedVariable schema from the OpenAPI specification
type PublishedVariable struct {
	Subscribed_id string `json:"subscribed_id"` // The ID of the variable that is used by subscribing files. This ID changes every time the variable is modified and published.
	Updatedat string `json:"updatedAt"` // The UTC ISO 8601 time at which the variable was last updated.
	Variablecollectionid string `json:"variableCollectionId"` // The id of the variable collection that contains this variable.
	Id string `json:"id"` // The unique identifier of this variable.
	Key string `json:"key"` // The key of this variable.
	Name string `json:"name"` // The name of this variable.
	Resolveddatatype string `json:"resolvedDataType"` // The resolved type of the variable.
}

// VectorNode represents the VectorNode schema from the OpenAPI specification
type VectorNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "VECTOR"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
}

// ConnectorNode represents the ConnectorNode schema from the OpenAPI specification
type ConnectorNode struct {
	Textbackground ConnectorTextBackground `json:"textBackground,omitempty"`
	TypeField string `json:"type"` // The type of this node, represented by the string literal "CONNECTOR"
	Connectorend interface{} `json:"connectorEnd"` // Stores canvas location for a connector start/end point.
	Connectorendstrokecap string `json:"connectorEndStrokeCap"` // A string enum describing the end cap of the end of the connector.
	Connectorlinetype string `json:"connectorLineType"` // Connector line type.
	Connectorstart interface{} `json:"connectorStart"` // Stores canvas location for a connector start/end point.
	Connectorstartstrokecap string `json:"connectorStartStrokeCap"` // A string enum describing the end cap of the start of the connector.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Characters string `json:"characters"` // Text contained within a text box.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
}

// LibraryAnalyticsComponentActionsByAsset represents the LibraryAnalyticsComponentActionsByAsset schema from the OpenAPI specification
type LibraryAnalyticsComponentActionsByAsset struct {
	Component_name string `json:"component_name"` // Name of the component.
	Component_set_key string `json:"component_set_key,omitempty"` // Unique, stable id of the component set that this component belongs to.
	Component_set_name string `json:"component_set_name,omitempty"` // Name of the component set that this component belongs to.
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
	Component_key string `json:"component_key"` // Unique, stable id of the component.
}

// LibraryAnalyticsVariableUsagesByAsset represents the LibraryAnalyticsVariableUsagesByAsset schema from the OpenAPI specification
type LibraryAnalyticsVariableUsagesByAsset struct {
	Files_using float64 `json:"files_using"` // The number of files using the variable within the organization.
	Teams_using float64 `json:"teams_using"` // The number of teams using the variable within the organization.
	Usages float64 `json:"usages"` // The number of usages of the variable within the organization.
	Variable_key string `json:"variable_key"` // Unique, stable id of the variable.
	Variable_name string `json:"variable_name"` // The name of the variable.
	Variable_type string `json:"variable_type"` // The type of the variable.
	Collection_key string `json:"collection_key"` // Unique, stable id of the collection the variable belongs to.
	Collection_name string `json:"collection_name"` // The name of the collection the variable belongs to.
}

// LibraryAnalyticsStyleActionsByAsset represents the LibraryAnalyticsStyleActionsByAsset schema from the OpenAPI specification
type LibraryAnalyticsStyleActionsByAsset struct {
	Style_type string `json:"style_type"` // The type of the style.
	Week string `json:"week"` // The date in ISO 8601 format. e.g. 2023-12-13
	Detachments float64 `json:"detachments"` // The number of detach events for this period.
	Insertions float64 `json:"insertions"` // The number of insertion events for this period.
	Style_key string `json:"style_key"` // Unique, stable id of the style.
	Style_name string `json:"style_name"` // The name of the style.
}

// LinkUnfurlNode represents the LinkUnfurlNode schema from the OpenAPI specification
type LinkUnfurlNode struct {
	TypeField string `json:"type"` // The type of this node, represented by the string literal "LINK_UNFURL"
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
}

// EllipseNode represents the EllipseNode schema from the OpenAPI specification
type EllipseNode struct {
	Arcdata ArcData `json:"arcData"` // Information about the arc properties of an ellipse. 0° is the x axis and increasing angles rotate clockwise.
	TypeField string `json:"type"` // The type of this node, represented by the string literal "ELLIPSE"
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Strokealign string `json:"strokeAlign,omitempty"` // Position of stroke relative to vector outline, as a string enum - `INSIDE`: stroke drawn inside the shape boundary - `OUTSIDE`: stroke drawn outside the shape boundary - `CENTER`: stroke drawn centered along the shape boundary
	Strokedashes []float64 `json:"strokeDashes,omitempty"` // An array of floating point numbers describing the pattern of dash length and gap lengths that the vector stroke will use when drawn. For example a value of [1, 2] indicates that the stroke will be drawn with a dash of length 1 followed by a gap of length 2, repeated.
	Strokejoin string `json:"strokeJoin,omitempty"` // A string enum with value of "MITER", "BEVEL", or "ROUND", describing how corners in vector paths are rendered.
	Strokeweight float64 `json:"strokeWeight,omitempty"` // The weight of strokes on the node.
	Strokes []interface{} `json:"strokes,omitempty"` // An array of stroke paints applied to the node.
	Strokecap string `json:"strokeCap,omitempty"` // A string enum describing the end caps of vector paths.
	Strokegeometry []Path `json:"strokeGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object stroke.
	Strokemiterangle float64 `json:"strokeMiterAngle,omitempty"` // Only valid if `strokeJoin` is "MITER". The corner angle, in degrees, below which `strokeJoin` will be set to "BEVEL" to avoid super sharp corners. By default this is 28.96 degrees.
	Fillgeometry []Path `json:"fillGeometry,omitempty"` // Only specified if parameter `geometry=paths` is used. An array of paths representing the object fill.
	Filloverridetable map[string]interface{} `json:"fillOverrideTable,omitempty"` // Map from ID to PaintOverride for looking up fill overrides. To see which regions are overriden, you must use the `geometry=paths` option. Each path returned may have an `overrideID` which maps to this table.
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Transitionnodeid string `json:"transitionNodeID,omitempty"` // Node ID of node to transition to in prototyping
	Interactions []Interaction `json:"interactions,omitempty"`
	Transitionduration float64 `json:"transitionDuration,omitempty"` // The duration of the prototyping transition on this node (in milliseconds). This will override the default transition duration on the prototype, for this node.
	Transitioneasing string `json:"transitionEasing,omitempty"` // This type is a string enum with the following possible values: - `EASE_IN`: Ease in with an animation curve similar to CSS ease-in. - `EASE_OUT`: Ease out with an animation curve similar to CSS ease-out. - `EASE_IN_AND_OUT`: Ease in and then out with an animation curve similar to CSS ease-in-out. - `LINEAR`: No easing, similar to CSS linear. - `EASE_IN_BACK`: Ease in with an animation curve that moves past the initial keyframe's value and then accelerates as it reaches the end. - `EASE_OUT_BACK`: Ease out with an animation curve that starts fast, then slows and goes past the ending keyframe's value. - `EASE_IN_AND_OUT_BACK`: Ease in and then out with an animation curve that overshoots the initial keyframe's value, then accelerates quickly before it slows and overshoots the ending keyframes value. - `CUSTOM_CUBIC_BEZIER`: User-defined cubic bezier curve. - `GENTLE`: Gentle animation similar to react-spring. - `QUICK`: Quick spring animation, great for toasts and notifications. - `BOUNCY`: Bouncy spring, for delightful animations like a heart bounce. - `SLOW`: Slow spring, useful as a steady, natural way to scale up fullscreen content. - `CUSTOM_SPRING`: User-defined spring animation.
}

// ConnectorTextBackground represents the ConnectorTextBackground schema from the OpenAPI specification
type ConnectorTextBackground struct {
	Cornerradius float64 `json:"cornerRadius,omitempty"` // Radius of each corner if a single radius is set for all corners
	Cornersmoothing float64 `json:"cornerSmoothing,omitempty"` // A value that lets you control how "smooth" the corners are. Ranges from 0 to 1. 0 is the default and means that the corner is perfectly circular. A value of 0.6 means the corner matches the iOS 7 "squircle" icon shape. Other values produce various other curves.
	Rectanglecornerradii []float64 `json:"rectangleCornerRadii,omitempty"` // Array of length 4 of the radius of each corner of the frame, starting in the top left and proceeding clockwise. Values are given in the order top-left, top-right, bottom-right, bottom-left.
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
}

// Hyperlink represents the Hyperlink schema from the OpenAPI specification
type Hyperlink struct {
	Nodeid string `json:"nodeID,omitempty"` // The ID of the node that the hyperlink points to, if `type` is `NODE`.
	TypeField string `json:"type"` // The type of hyperlink. Can be either `URL` or `NODE`.
	Url string `json:"url,omitempty"` // The URL that the hyperlink points to, if `type` is `URL`.
}

// HasEffectsTrait represents the HasEffectsTrait schema from the OpenAPI specification
type HasEffectsTrait struct {
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
}

// MeasurementOffsetInner represents the MeasurementOffsetInner schema from the OpenAPI specification
type MeasurementOffsetInner struct {
	TypeField string `json:"type"`
	Relative float64 `json:"relative"`
}

// NormalBlurEffect represents the NormalBlurEffect schema from the OpenAPI specification
type NormalBlurEffect struct {
	Blurtype string `json:"blurType,omitempty"` // The string literal 'NORMAL' representing the blur type. Always check the blurType before reading other properties.
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // The variables bound to a particular field on this blur effect
	Radius float64 `json:"radius"` // Radius of the blur effect
	TypeField string `json:"type"` // A string literal representing the effect's type. Always check the type before reading other properties.
	Visible bool `json:"visible"` // Whether this blur is active.
}

// StickyNode represents the StickyNode schema from the OpenAPI specification
type StickyNode struct {
	Authorvisible bool `json:"authorVisible,omitempty"` // If true, author name is visible.
	TypeField string `json:"type"` // The type of this node, represented by the string literal "STICKY"
	Sharedplugindata interface{} `json:"sharedPluginData,omitempty"` // Data written by plugins that is visible to all plugins. Requires the `pluginData` parameter to include the string "shared".
	Componentpropertyreferences map[string]interface{} `json:"componentPropertyReferences,omitempty"` // A mapping of a layer's property to component property name of component properties attached to this node. The component property name can be used to look up more information on the corresponding component's or component set's componentPropertyDefinitions.
	Locked bool `json:"locked,omitempty"` // If true, layer is locked and cannot be edited
	Plugindata interface{} `json:"pluginData,omitempty"` // Data written by plugins that is visible only to the plugin that wrote it. Requires the `pluginData` to include the ID of the plugin.
	TypeField string `json:"type"` // The type of the node
	Boundvariables map[string]interface{} `json:"boundVariables,omitempty"` // A mapping of field to the variables applied to this field. Most fields will only map to a single `VariableAlias`. However, for properties like `fills`, `strokes`, `size`, `componentProperties`, and `textRangeFills`, it is possible to have multiple variables bound to the field.
	Id string `json:"id"` // A string uniquely identifying this node within the document.
	Scrollbehavior string `json:"scrollBehavior"` // How layer should be treated when the frame is resized
	Visible bool `json:"visible,omitempty"` // Whether or not the node is visible on the canvas.
	Isfixed bool `json:"isFixed,omitempty"` // Whether the layer is fixed while the parent is scrolling
	Rotation float64 `json:"rotation,omitempty"` // The rotation of the node, if not 0.
	Explicitvariablemodes map[string]interface{} `json:"explicitVariableModes,omitempty"` // A mapping of variable collection ID to mode ID representing the explicitly set modes for this node.
	Name string `json:"name"` // The name given to the node by the user in the tool.
	Size Vector `json:"size,omitempty"` // A 2d vector.
	Layoutalign string `json:"layoutAlign,omitempty"` // Determines if the layer should stretch along the parent's counter axis. This property is only provided for direct children of auto-layout frames. - `INHERIT` - `STRETCH` In previous versions of auto layout, determined how the layer is aligned inside an auto-layout frame. This property is only provided for direct children of auto-layout frames. - `MIN` - `CENTER` - `MAX` - `STRETCH` In horizontal auto-layout frames, "MIN" and "MAX" correspond to "TOP" and "BOTTOM". In vertical auto-layout frames, "MIN" and "MAX" correspond to "LEFT" and "RIGHT".
	Absoluteboundingbox interface{} `json:"absoluteBoundingBox"` // Bounding box of the node in absolute space coordinates.
	Gridcolumnanchorindex float64 `json:"gridColumnAnchorIndex,omitempty"` // The index of the column that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Minheight float64 `json:"minHeight,omitempty"` // The minimum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Gridcolumncount float64 `json:"gridColumnCount,omitempty"` // The number of columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowcount float64 `json:"gridRowCount,omitempty"` // The number of rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowspan float64 `json:"gridRowSpan,omitempty"` // The number of rows that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Layoutsizingvertical string `json:"layoutSizingVertical,omitempty"` // The vertical sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Gridcolumnssizing string `json:"gridColumnsSizing,omitempty"` // The string for the CSS grid-template-columns property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutgrow float64 `json:"layoutGrow,omitempty"` // This property is applicable only for direct children of auto-layout frames, ignored otherwise. Determines whether a layer should stretch along the parent's primary axis. A `0` corresponds to a fixed size and `1` corresponds to stretch.
	Gridrowanchorindex float64 `json:"gridRowAnchorIndex,omitempty"` // The index of the row that a GRID frame's child should be anchored to. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Maxheight float64 `json:"maxHeight,omitempty"` // The maximum height of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Maxwidth float64 `json:"maxWidth,omitempty"` // The maximum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Preserveratio bool `json:"preserveRatio,omitempty"` // Keep height and width constrained to same ratio.
	Relativetransform [][]float64 `json:"relativeTransform,omitempty"` // A transformation matrix is standard way in computer graphics to represent translation and rotation. These are the top two rows of a 3x3 matrix. The bottom row of the matrix is assumed to be [0, 0, 1]. This is known as an affine transform and is enough to represent translation, rotation, and skew. The identity transform is [[1, 0, 0], [0, 1, 0]]. A translation matrix will typically look like: ``` [[1, 0, tx], [0, 1, ty]] ``` and a rotation matrix will typically look like: ``` [[cos(angle), sin(angle), 0], [-sin(angle), cos(angle), 0]] ``` Another way to think about this transform is as three vectors: - The x axis (t[0][0], t[1][0]) - The y axis (t[0][1], t[1][1]) - The translation offset (t[0][2], t[1][2]) The most common usage of the Transform matrix is the `relativeTransform property`. This particular usage of the matrix has a few additional restrictions. The translation offset can take on any value but we do enforce that the axis vectors are unit vectors (i.e. have length 1). The axes are not required to be at 90° angles to each other.
	Gridcolumngap float64 `json:"gridColumnGap,omitempty"` // The distance between columns in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Gridrowgap float64 `json:"gridRowGap,omitempty"` // The distance between rows in the grid layout. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutpositioning string `json:"layoutPositioning,omitempty"` // Determines whether a layer's size and position should be determined by auto-layout settings or manually adjustable.
	Gridrowssizing string `json:"gridRowsSizing,omitempty"` // The string for the CSS grid-template-rows property. This property is only applicable for auto-layout frames with `layoutMode: "GRID"`.
	Layoutsizinghorizontal string `json:"layoutSizingHorizontal,omitempty"` // The horizontal sizing setting on this auto-layout frame or frame child. - `FIXED` - `HUG`: only valid on auto-layout frames and text nodes - `FILL`: only valid on auto-layout frame children
	Minwidth float64 `json:"minWidth,omitempty"` // The minimum width of the frame. This property is only applicable for auto-layout frames or direct children of auto-layout frames.
	Constraints LayoutConstraint `json:"constraints,omitempty"` // Layout constraint relative to containing Frame
	Absoluterenderbounds interface{} `json:"absoluteRenderBounds"` // The actual bounds of a node accounting for drop shadows, thick strokes, and anything else that may fall outside the node's regular bounding box defined in `x`, `y`, `width`, and `height`. The `x` and `y` inside this property represent the absolute position of the node on the page. This value will be `null` if the node is invisible.
	Gridchildhorizontalalign string `json:"gridChildHorizontalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the horizontal direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridcolumnspan float64 `json:"gridColumnSpan,omitempty"` // The number of columns that a GRID frame's child should span. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Gridchildverticalalign string `json:"gridChildVerticalAlign,omitempty"` // Determines how a GRID frame's child should be aligned in the vertical direction within its grid area. This property is only applicable for direct children of frames with `layoutMode: "GRID"`.
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Opacity of the node
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
	Ismask bool `json:"isMask,omitempty"` // Does this node mask sibling nodes in front of it?
	Ismaskoutline bool `json:"isMaskOutline,omitempty"` // True if maskType is VECTOR. This field is deprecated; use maskType instead.
	Masktype string `json:"maskType,omitempty"` // If this layer is a mask, this property describes the operation used to mask the layer's siblings. The value may be one of the following: - ALPHA: the mask node's alpha channel will be used to determine the opacity of each pixel in the masked result. - VECTOR: if the mask node has visible fill paints, every pixel inside the node's fill regions will be fully visible in the masked result. If the mask has visible stroke paints, every pixel inside the node's stroke regions will be fully visible in the masked result. - LUMINANCE: the luminance value of each pixel of the mask node will be used to determine the opacity of that pixel in the masked result.
	Effects []DropShadowEffect `json:"effects"` // An array of effects attached to this node (see effects section for more details)
	Exportsettings []ExportSetting `json:"exportSettings,omitempty"` // An array of export settings representing images to export from the node.
	Characters string `json:"characters"` // Text contained within a text box.
}

// Constraint represents the Constraint schema from the OpenAPI specification
type Constraint struct {
	Value float64 `json:"value"` // See type property for effect of this field.
	TypeField string `json:"type"` // Type of constraint to apply: - `SCALE`: Scale by `value`. - `WIDTH`: Scale proportionally and set width to `value`. - `HEIGHT`: Scale proportionally and set height to `value`.
}

// OnMediaHitTrigger represents the OnMediaHitTrigger schema from the OpenAPI specification
type OnMediaHitTrigger struct {
	Mediahittime float64 `json:"mediaHitTime"`
	TypeField string `json:"type"`
}

// WebhookFileCommentPayload represents the WebhookFileCommentPayload schema from the OpenAPI specification
type WebhookFileCommentPayload struct {
	Passcode string `json:"passcode"` // The passcode specified when the webhook was created, should match what was initially provided
	Timestamp string `json:"timestamp"` // UTC ISO 8601 timestamp of when the event was triggered.
	Webhook_id string `json:"webhook_id"` // The id of the webhook that caused the callback
	Event_type string `json:"event_type"`
	File_key string `json:"file_key"` // The key of the file that was commented on
	File_name string `json:"file_name"` // The name of the file that was commented on
	Mentions []User `json:"mentions,omitempty"` // Users that were mentioned in the comment
	Triggered_by User `json:"triggered_by"` // A description of a user.
	Comment []CommentFragment `json:"comment"` // Contents of the comment itself
	Comment_id string `json:"comment_id"` // Unique identifier for comment
	Created_at string `json:"created_at"` // The UTC ISO 8601 time at which the comment was left
}

// PublishedStyle represents the PublishedStyle schema from the OpenAPI specification
type PublishedStyle struct {
	Description string `json:"description"` // The description of the style as entered by the publisher.
	Key string `json:"key"` // The unique identifier for the style
	Name string `json:"name"` // The name of the style.
	Style_type string `json:"style_type"` // The type of style
	Node_id string `json:"node_id"` // ID of the style node within the figma file
	Thumbnail_url string `json:"thumbnail_url,omitempty"` // A URL to a thumbnail image of the style.
	File_key string `json:"file_key"` // The unique identifier of the Figma file that contains the style.
	Sort_position string `json:"sort_position"` // A user specified order number by which the style can be sorted.
	Created_at string `json:"created_at"` // The UTC ISO 8601 time when the style was created.
	Updated_at string `json:"updated_at"` // The UTC ISO 8601 time when the style was last updated.
	User User `json:"user"` // A description of a user.
}

// RGB represents the RGB schema from the OpenAPI specification
type RGB struct {
	R float64 `json:"r"` // Red channel value, between 0 and 1.
	B float64 `json:"b"` // Blue channel value, between 0 and 1.
	G float64 `json:"g"` // Green channel value, between 0 and 1.
}

// BasePaint represents the BasePaint schema from the OpenAPI specification
type BasePaint struct {
	Blendmode string `json:"blendMode"` // This type is a string enum with the following possible values Normal blends: - `PASS_THROUGH` (only applicable to objects with children) - `NORMAL` Darken: - `DARKEN` - `MULTIPLY` - `LINEAR_BURN` - `COLOR_BURN` Lighten: - `LIGHTEN` - `SCREEN` - `LINEAR_DODGE` - `COLOR_DODGE` Contrast: - `OVERLAY` - `SOFT_LIGHT` - `HARD_LIGHT` Inversion: - `DIFFERENCE` - `EXCLUSION` Component: - `HUE` - `SATURATION` - `COLOR` - `LUMINOSITY`
	Opacity float64 `json:"opacity,omitempty"` // Overall opacity of paint (colors within the paint can also have opacity values which would blend with this)
	Visible bool `json:"visible,omitempty"` // Is the paint enabled?
}

// TextPathPropertiesTrait represents the TextPathPropertiesTrait schema from the OpenAPI specification
type TextPathPropertiesTrait struct {
	Style TextPathTypeStyle `json:"style"`
	Styleoverridetable map[string]interface{} `json:"styleOverrideTable"` // Map from ID to TextPathTypeStyle for looking up style overrides.
	Characterstyleoverrides []float64 `json:"characterStyleOverrides"` // The array corresponds to characters in the text box, where each element references the 'styleOverrideTable' to apply specific styles to each character. The array's length can be less than or equal to the number of characters due to the removal of trailing zeros. Elements with a value of 0 indicate characters that use the default type style. If the array is shorter than the total number of characters, the characters beyond the array's length also use the default style.
	Characters string `json:"characters"` // The raw characters in the text path node.
	Layoutversion float64 `json:"layoutVersion,omitempty"` // Internal property, preserved for backward compatibility. Avoid using this value.
}

// MinimalFillsTrait represents the MinimalFillsTrait schema from the OpenAPI specification
type MinimalFillsTrait struct {
	Fills []interface{} `json:"fills"` // An array of fill paints applied to the node.
	Styles map[string]interface{} `json:"styles,omitempty"` // A mapping of a StyleType to style ID (see Style) of styles present on this node. The style ID can be used to look up more information about the style in the top-level styles field.
}
