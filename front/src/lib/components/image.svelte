<script>
	let {image, width} = $props();

</script>

<div class="preview-container">
	<img src={image} alt="uploaded file" class="preview-image">
</div>

<style>
	.preview-container{
	    position: relative;
	    width: 100%;
	    border-radius: 8px;
	    overflow: hidden;
	    border: 1px solid #e2e8f0;
	    display:grid;
	    justify-items:center;
	}

	.preview-image{
	    width: 100%;
	    height: auto;
	    max-height: 350px;
	    object-fit: contain;
	    display: block;
	    background: ivory;
	}
</style>