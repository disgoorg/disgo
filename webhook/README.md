# webhook

[Webhook](https://discord.com/developers/docs/resources/webhook) module of [disgo](https://github.com/disgoorg/disgo)

### Usage

Import the package into your project.

```go
import "github.com/disgoorg/disgo/webhook"
```

Create a new Webhook by `webhook_id` and `webhook_token`. (*This WebhookClient should be created once as it holds important state*)

```go
client := webhook.New(snowflake.ID(123456789123456789), "webhookToken")

client, err := webhook.NewWithURL("webhookURL")
```

`webhook.New` takes a vararg of type `webhook.ConfigOpt` as third argument which lets you pass additional optional parameter like a custom logger, rest client, etc

### Optional Arguments

```go
client := webhook.New(snowflake.ID(123456789123456789), "webhookToken",
	webhook.WithLogger(slog.Default()),
	webhook.WithDefaultAllowedMentions(discord.AllowedMentions{
		RepliedUser: false,
	}),
)
```

### Send Message

You can send a message as following

```go
client := webhook.New(snowflake.ID(123456789123456789), "webhookToken")

message, err := client.CreateContent("hello world!")

message, err := client.CreateEmbeds([]discord.Embed{
	discord.NewEmbed().WithDescription("hello world!"),
})

message, err := client.CreateMessage(discord.NewWebhookMessageCreate().
	WithContent("hello world!"),
	rest.CreateWebhookMessageParams{},
)

message, err := client.CreateMessage(discord.WebhookMessageCreate{
	Content: "hello world!",
}, rest.CreateWebhookMessageParams{})
```

### Edit Message

Messages can also be edited

```go
client := webhook.New(snowflake.ID(123456789123456789), "webhookToken")

message, err := client.UpdateContent(870741249114652722, "hello world!")

message, err := client.UpdateEmbeds(870741249114652722, []discord.Embed{
	discord.NewEmbed().WithDescription("hello world!"),
})

message, err := client.UpdateMessage(870741249114652722, discord.NewWebhookMessageUpdate().
	WithContent("hello world!"),
	rest.UpdateWebhookMessageParams{},
)

message, err := client.UpdateMessage(870741249114652722, discord.WebhookMessageUpdate{
	Content: omit.Ptr("hello world!"),
}, rest.UpdateWebhookMessageParams{})
```

### Delete Message

or deleted

```go
client := webhook.New(snowflake.ID(123456789123456789), "webhookToken")

err := client.DeleteMessage(870741249114652722)
```

### Full Example

a full example can be found [here](https://github.com/disgoorg/disgo/blob/master/_examples/rest/webhook/main.go)